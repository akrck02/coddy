package watch

import (
	"slices"
	"sync"
)

// Fake is a Watcher driven by hand, for tests: Tell gives a batch as a disk would, and it
// gathers and closes as Poll does.
type Fake struct {
	lock    sync.Mutex
	watched []string
	changed chan Batch
	closed  bool
}

// NewFake is a fake watching nothing yet.
func NewFake() *Fake { return &Fake{changed: make(chan Batch, 1)} }

// Watch keeps the folders to watch, for Watched.
func (fake *Fake) Watch(folders []string) error {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	fake.watched = append([]string(nil), folders...)
	return nil
}

// Watched are the folders the last Watch asked for.
func (fake *Fake) Watched() []string {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	return fake.watched
}

// Tell gives a batch as a watcher does, never waiting: while the batch before is unread, the
// two join, each folder once, up to the later Last. After Close it tells nothing.
func (fake *Fake) Tell(batch Batch) {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	if fake.closed {
		return
	}
	select {
	case unread := <-fake.changed:
		batch.Folders = slices.Clone(batch.Folders) // the caller's slice is left as it was
		for _, folder := range unread.Folders {
			if !slices.Contains(batch.Folders, folder) {
				batch.Folders = append(batch.Folders, folder)
			}
		}
		if unread.Last.After(batch.Last) {
			batch.Last = unread.Last
		}
	default:
	}
	fake.changed <- batch // the one place in the channel is free: the unread batch was taken
}

// Changed gives the batches told.
func (fake *Fake) Changed() <-chan Batch { return fake.changed }

// Close closes Changed; closing again does nothing.
func (fake *Fake) Close() error {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	if !fake.closed {
		fake.closed = true
		close(fake.changed)
	}
	return nil
}
