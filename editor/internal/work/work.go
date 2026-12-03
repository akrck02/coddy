// Package work runs slow jobs off the interface's goroutine and brings each result back to it.
package work

import "context"

// readerLimit is how many repositories are read at once, so many projects do not start dozens of git processes.
const readerLimit = 6

// Queue runs jobs in the background and applies their results on the interface's goroutine. A
// job replaces the running one of the same key, cancelling it and dropping its result.
type Queue struct {
	synchronous bool // for a capture or a test: one frame to show the result in
	results     chan func()
	running     map[string]*job
	readers     chan struct{}
	wake        func()
}

type job struct {
	cancel   context.CancelFunc
	replaced bool // only touched on the interface's goroutine
}

// New makes a queue that calls wake when a result comes back; a synchronous one runs each job at once.
func New(synchronous bool, wake func()) *Queue {
	return &Queue{
		synchronous: synchronous,
		results:     make(chan func(), 256),
		running:     map[string]*job{},
		readers:     make(chan struct{}, readerLimit),
		wake:        wake,
	}
}

// Synchronous tells whether the queue runs each job at once, for a capture or a test.
func (work *Queue) Synchronous() bool { return work.synchronous }

// Run starts a job, which returns what to apply on the interface's goroutine, or nil once
// cancelled. An empty key replaces nothing.
func (work *Queue) Run(key string, do func(stop context.Context) func()) {
	work.RunSettling(key, do, nil)
}

// RunSettling is Run, calling settle once the job is over, however it ended.
func (work *Queue) RunSettling(key string, do func(stop context.Context) func(), settle func()) {
	stop, cancel := context.WithCancel(context.Background())
	current := &job{cancel: cancel}
	if key != "" {
		work.Cancel(key)
		work.running[key] = current
	}
	finish := func(apply func()) func() {
		return func() {
			if key != "" && work.running[key] == current {
				delete(work.running, key)
			}
			if settle != nil {
				settle()
			}
			if current.replaced || apply == nil {
				return
			}
			apply()
		}
	}
	if work.synchronous {
		finish(do(stop))()
		cancel()
		return
	}
	go func() {
		defer cancel()
		work.results <- finish(do(stop))
		work.wake()
	}()
}

// WhenDone runs then on the interface's goroutine once done is closed, even on a synchronous queue.
func (work *Queue) WhenDone(done <-chan struct{}, then func()) {
	go func() {
		<-done
		work.Post(then)
	}()
}

// Post hands apply to the interface's goroutine from any goroutine: the next Take runs it. It
// waits while the results not yet taken fill the queue.
func (work *Queue) Post(apply func()) {
	work.results <- apply
	work.wake()
}

// Cancel stops the job running under a key, if any, and drops its result.
func (work *Queue) Cancel(key string) {
	if older, found := work.running[key]; found {
		older.replaced = true
		older.cancel()
		delete(work.running, key)
	}
}

// Take applies the results that came back since the last frame.
func (work *Queue) Take() {
	for {
		select {
		case apply := <-work.results:
			apply()
		default:
			return
		}
	}
}

// Read runs reading once a reader is free; false when cancelled first.
func (work *Queue) Read(stop context.Context, reading func()) bool {
	select {
	case work.readers <- struct{}{}:
	case <-stop.Done():
		return false
	}
	defer func() { <-work.readers }()
	if stop.Err() != nil {
		return false
	}
	reading()
	return true
}
