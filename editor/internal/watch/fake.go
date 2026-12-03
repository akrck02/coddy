package watch

import "sync"

// Fake is a Watcher driven by hand, for tests: Tell gives a batch as a disk would.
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

// Tell gives a batch to whoever reads Changed, waiting until the one before was read.
func (fake *Fake) Tell(batch Batch) { fake.changed <- batch }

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
