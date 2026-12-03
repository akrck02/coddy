package watch

import (
	"os"
	"sync"
	"time"
)

// pollCostTimes is how many times a pass's cost the poll waits between passes, so polling takes
// about 1 % of a core however many folders it reads.
const pollCostTimes = 100

// minimumPollInterval is the shortest wait between passes, for a few small folders.
const minimumPollInterval = time.Second

// Poll is a Watcher that reads each folder at intervals and compares its entries' names, sizes and
// modification times. It works on every system, and stands in where the system tells nothing.
type Poll struct {
	lock     sync.Mutex
	listings map[string]listing // by folder
	gathered burst
	changed  chan Batch
	stop     chan struct{}
	once     sync.Once
	// clock tells the time a folder was read at: time.Now, or a test's
	clock func() time.Time
}

// NewPoll is a poll watching nothing yet; Close stops it.
func NewPoll() *Poll {
	poll := newPoll()
	go poll.run()
	return poll
}

// newPoll is a poll that does not run on its own, for tests that call pass.
func newPoll() *Poll {
	return &Poll{listings: map[string]listing{}, changed: make(chan Batch, 1), stop: make(chan struct{}), clock: time.Now}
}

// Watch watches these folders and forgets the others. A new one is read at the next pass, and
// only what changes after that is told; Watch itself reads nothing, as it runs on the caller's
// goroutine.
func (poll *Poll) Watch(folders []string) error {
	listings := make(map[string]listing, len(folders))
	poll.lock.Lock()
	defer poll.lock.Unlock()
	for _, folder := range folders {
		listings[folder] = poll.listings[folder]
	}
	poll.listings = listings
	return nil
}

// Changed gives the batches; Close closes it.
func (poll *Poll) Changed() <-chan Batch { return poll.changed }

// Close stops polling and closes Changed.
func (poll *Poll) Close() error {
	poll.once.Do(func() { close(poll.stop) })
	return nil
}

// listing is a fingerprint of a folder's entries; read is false until a pass has read it.
type listing struct {
	read  bool
	print uint64
}

// run passes over the folders until Close, waiting pollCostTimes a pass's cost between passes.
func (poll *Poll) run() {
	defer close(poll.changed)
	wait := time.Duration(0)
	for {
		select {
		case <-poll.stop:
			return
		case <-time.After(wait):
		}
		began := time.Now()
		poll.pass()
		wait = max(minimumPollInterval, pollCostTimes*time.Since(began))
		poll.tell(poll.clock())
	}
}

// pass reads each folder watched and gathers those whose entries changed since the pass before.
// Each is stamped with the clock once read, not as the pass began: a file written while the pass
// reads the folders before it would otherwise be told before it was written, and a reading begun
// in between would be skipped without seeing it. The disk is read without the lock, so Watch never
// waits for it.
func (poll *Poll) pass() {
	poll.lock.Lock()
	folders := make([]string, 0, len(poll.listings))
	for folder := range poll.listings {
		folders = append(folders, folder)
	}
	poll.lock.Unlock()
	read := make(map[string]reading, len(folders))
	for _, folder := range folders {
		print := fingerprintOf(folder)
		read[folder] = reading{print: print, at: poll.clock()}
	}
	poll.lock.Lock()
	defer poll.lock.Unlock()
	for folder, now := range read {
		before, watched := poll.listings[folder]
		if !watched {
			continue // forgotten during the pass
		}
		if before.read && before.print != now.print {
			poll.gathered.add(folder, now.at)
		}
		poll.listings[folder] = listing{read: true, print: now.print}
	}
}

// reading is a folder's fingerprint and the time it was read at.
type reading struct {
	print uint64
	at    time.Time
}

// tell gives the changes gathered as a batch when they are due at now. It never waits: while the
// batch before is unread, the changes stay gathered and join the next one.
func (poll *Poll) tell(now time.Time) {
	poll.lock.Lock()
	defer poll.lock.Unlock()
	if !poll.gathered.due(now) {
		return
	}
	select {
	case poll.changed <- Batch{Folders: poll.gathered.folders, Last: poll.gathered.last}:
		poll.gathered.take(now)
	default:
	}
}

// fingerprintOf sums up a folder's entries: their names, sizes and modification times. A folder
// that cannot be read sums up to 0, so one that is removed, or comes back, is a change.
func fingerprintOf(folder string) uint64 {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return 0
	}
	sum := uint64(fnvOffset)
	for _, entry := range entries {
		information, err := entry.Info()
		if err != nil {
			continue // removed while read: the next pass sees it gone
		}
		sum = mixString(sum, entry.Name())
		sum = mixNumber(mixNumber(sum, uint64(information.Size())), uint64(information.ModTime().UnixNano()))
	}
	return sum
}

// The 64-bit FNV-1a hash's starting value and prime (http://www.isthe.com/chongo/tech/comp/fnv/),
// written out so a pass sums without allocating.
const (
	fnvOffset = 14695981039346656037
	fnvPrime  = 1099511628211
)

// mixString adds a name to a sum, and a 0 after it, so "a1" then 2 differs from "a" then 12.
func mixString(sum uint64, text string) uint64 {
	for index := range len(text) {
		sum = (sum ^ uint64(text[index])) * fnvPrime
	}
	return sum * fnvPrime
}

// mixNumber adds a number's eight bytes to a sum.
func mixNumber(sum, number uint64) uint64 {
	for range 8 {
		sum = (sum ^ (number & 0xff)) * fnvPrime
		number >>= 8
	}
	return sum
}
