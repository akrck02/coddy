package watch

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// heard are the changes to a folder's entries an Inotify listens for: one added, removed, moved
// in or out, written, or touched, as a poll would see by its names, sizes and times.
const heard = syscall.IN_CREATE | syscall.IN_DELETE | syscall.IN_MOVED_FROM | syscall.IN_MOVED_TO |
	syscall.IN_MODIFY | syscall.IN_CLOSE_WRITE | syscall.IN_ATTRIB | syscall.IN_ONLYDIR

// tellEvery is how often gathered changes are checked against the burst rule while there are any.
const tellEvery = quietTime / 4

// eventsBufferSize holds many events per read: a checkout brings thousands at once.
const eventsBufferSize = 64 * 1024

// inotify is a Watcher told by Linux's inotify: no cost while the disk is quiet, one watch per
// folder. A folder created inside one watched is watched at once, with its own, and told, so what
// was written in it before its watch is read once. When the kernel's queue overflows, every folder
// is told; where the kernel allows no more watches, the folders left are polled.
type inotify struct {
	lock     sync.Mutex
	events   *os.File // the inotify instance, read on its own goroutine
	byWatch  map[int32]string
	byFolder map[string]int32
	gathered burst
	fallback *Poll    // polls the folders inotify could not watch, nil until one could not
	polled   []string // the folders the fallback polls
	changed  chan Batch
	nudge    chan struct{}
	stop     chan struct{}
	once     sync.Once
	done     sync.WaitGroup
	// addWatch is syscall.InotifyAddWatch; tests replace it to run out of watches
	addWatch func(instance int, path string, mask uint32) (int, error)
}

// New is the watcher that suits this system: inotify, else a poll where it cannot start, as when
// the user has no inotify instances left.
func New() Watcher {
	if watcher, err := newInotify(); err == nil {
		return watcher
	}
	return NewPoll()
}

// newInotify starts an inotify instance watching nothing yet; Close stops it.
func newInotify() (*inotify, error) {
	instance, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
	if err != nil {
		return nil, err
	}
	watcher := &inotify{events: os.NewFile(uintptr(instance), "inotify"), byWatch: map[int32]string{},
		byFolder: map[string]int32{}, changed: make(chan Batch, 1), nudge: make(chan struct{}, 1),
		stop: make(chan struct{}), addWatch: syscall.InotifyAddWatch}
	watcher.done.Add(2)
	go watcher.read()
	go watcher.tell()
	return watcher, nil
}

// Watch watches these folders and forgets the others, the folders it added itself included.
func (watcher *inotify) Watch(folders []string) error {
	watcher.lock.Lock()
	defer watcher.lock.Unlock()
	wanted := make(map[string]bool, len(folders))
	for _, folder := range folders {
		wanted[folder] = true
	}
	for folder, watch := range watcher.byFolder {
		if !wanted[folder] {
			watcher.forget(folder, watch)
		}
	}
	var polled []string
	for _, folder := range folders {
		if !watcher.add(folder) {
			polled = append(polled, folder)
		}
	}
	return watcher.poll(polled)
}

// add watches a folder, unless it is watched; false when inotify cannot, and a poll must.
func (watcher *inotify) add(folder string) bool {
	if _, watched := watcher.byFolder[folder]; watched {
		return true
	}
	watch, err := watcher.addWatch(int(watcher.events.Fd()), folder, heard)
	if errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) {
		return true // gone already: the folder above it tells the change
	}
	if err != nil {
		return false // ENOSPC, most often: no watches are left
	}
	watcher.byWatch[int32(watch)], watcher.byFolder[folder] = folder, int32(watch)
	return true
}

// forget stops watching a folder.
func (watcher *inotify) forget(folder string, watch int32) {
	delete(watcher.byFolder, folder)
	delete(watcher.byWatch, watch)
	// a folder removed lost its watch already, and an error here says only that
	_, _ = syscall.InotifyRmWatch(int(watcher.events.Fd()), uint32(watch))
}

// poll hands the folders inotify could not watch to a poll, which tells through this watcher.
func (watcher *inotify) poll(folders []string) error {
	watcher.polled = folders
	if len(folders) == 0 && watcher.fallback == nil {
		return nil
	}
	if watcher.fallback == nil {
		watcher.fallback = NewPoll()
		watcher.done.Add(1)
		go watcher.follow(watcher.fallback)
	}
	return watcher.fallback.Watch(folders)
}

// follow gathers the changes a poll tells, as heard now, until it is closed.
func (watcher *inotify) follow(poll *Poll) {
	defer watcher.done.Done()
	for batch := range poll.Changed() {
		watcher.lock.Lock()
		for _, folder := range batch.Folders {
			watcher.gathered.add(folder, time.Now())
		}
		watcher.lock.Unlock()
		watcher.wake()
	}
}

// read reads the kernel's events until Close, gathering the folders they changed.
func (watcher *inotify) read() {
	defer watcher.done.Done()
	buffer := make([]byte, eventsBufferSize)
	for {
		count, err := watcher.events.Read(buffer)
		if err != nil {
			return // closed
		}
		watcher.lock.Lock()
		watcher.handle(buffer[:count], time.Now())
		watcher.lock.Unlock()
		watcher.wake()
	}
}

// wake tells the teller something was gathered, without waiting.
func (watcher *inotify) wake() {
	select {
	case watcher.nudge <- struct{}{}:
	default:
	}
}

// handle gathers the folders a read's events changed, as heard at now. A folder created inside
// one watched is watched at once, with the folders inside it; an overflow gathers every folder.
func (watcher *inotify) handle(events []byte, now time.Time) {
	for len(events) >= syscall.SizeofInotifyEvent {
		watch := int32(binary.NativeEndian.Uint32(events[0:]))
		mask := binary.NativeEndian.Uint32(events[4:])
		nameLength := int(binary.NativeEndian.Uint32(events[12:]))
		name := nullTerminated(events[syscall.SizeofInotifyEvent : syscall.SizeofInotifyEvent+nameLength])
		events = events[syscall.SizeofInotifyEvent+nameLength:]
		if mask&syscall.IN_Q_OVERFLOW != 0 {
			watcher.gatherEvery(now)
			continue
		}
		folder, watched := watcher.byWatch[watch]
		if !watched {
			continue // a watch forgotten while its events were on their way
		}
		if mask&syscall.IN_IGNORED != 0 {
			delete(watcher.byWatch, watch) // the folder was removed: its watch went with it
			delete(watcher.byFolder, folder)
			continue
		}
		watcher.gathered.add(folder, now)
		if mask&syscall.IN_ISDIR != 0 && mask&(syscall.IN_CREATE|syscall.IN_MOVED_TO) != 0 {
			watcher.addTree(filepath.Join(folder, name), now)
		}
	}
}

// addTree watches a folder just created and the folders inside it, and gathers each: what was
// written in them before their watch is read once, by whoever reads the batch.
func (watcher *inotify) addTree(folder string, now time.Time) {
	if !watcher.add(folder) {
		_ = watcher.poll(append(watcher.polled, folder)) // a poll's Watch never fails
	}
	watcher.gathered.add(folder, now)
	entries, err := os.ReadDir(folder)
	if err != nil {
		return // removed already: its parent's watch tells that
	}
	for _, entry := range entries {
		if entry.IsDir() {
			watcher.addTree(filepath.Join(folder, entry.Name()), now)
		}
	}
}

// gatherEvery gathers every folder watched, when the kernel lost events and cannot say which.
func (watcher *inotify) gatherEvery(now time.Time) {
	for folder := range watcher.byFolder {
		watcher.gathered.add(folder, now)
	}
}

// tell gives the changes gathered as a batch when the burst rule says they are due, checking every
// tellEvery while there are any, and never waiting for the batch before to be read.
func (watcher *inotify) tell() {
	defer watcher.done.Done()
	timer := time.NewTimer(tellEvery)
	defer timer.Stop()
	for {
		select {
		case <-watcher.stop:
			return
		case <-watcher.nudge:
		case <-timer.C:
		}
		watcher.lock.Lock()
		now := time.Now()
		if watcher.gathered.due(now) {
			select {
			case watcher.changed <- Batch{Folders: watcher.gathered.folders, Last: watcher.gathered.last}:
				watcher.gathered.take(now)
			default:
			}
		}
		waiting := len(watcher.gathered.folders) > 0
		watcher.lock.Unlock()
		if waiting {
			timer.Reset(tellEvery)
		}
	}
}

// Changed gives the batches; Close closes it.
func (watcher *inotify) Changed() <-chan Batch { return watcher.changed }

// Close stops watching, polling included, and closes Changed once every goroutine has ended.
func (watcher *inotify) Close() error {
	watcher.once.Do(func() {
		close(watcher.stop)
		_ = watcher.events.Close() // ends the read under way; the instance has nothing to flush
		watcher.lock.Lock()
		fallback := watcher.fallback
		watcher.lock.Unlock()
		if fallback != nil {
			_ = fallback.Close() // a poll's Close never fails
		}
		watcher.done.Wait()
		close(watcher.changed)
	})
	return nil
}

// nullTerminated is a name as the kernel writes it: padded with zero bytes to an even length.
func nullTerminated(name []byte) string {
	for index, character := range name {
		if character == 0 {
			return string(name[:index])
		}
	}
	return string(name)
}
