package fleet

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/work"
)

// fakeSettling is a server whose import settles as the test says.
type fakeSettling struct {
	exited  chan struct{}
	busy    atomic.Bool
	settled atomic.Bool
}

func (fake *fakeSettling) Exited() <-chan struct{} { return fake.exited }
func (fake *fakeSettling) Busy() bool              { return fake.busy.Load() }
func (fake *fakeSettling) Settled(time.Time) bool  { return fake.settled.Load() }
func newFakeSettling() *fakeSettling               { return &fakeSettling{exited: make(chan struct{})} }
func waitOf(test *testing.T, wait func() bool) bool {
	done := make(chan bool, 1)
	go func() { done <- wait() }()
	select {
	case result := <-done:
		return result
	case <-time.After(2 * time.Second):
		test.Fatal("the wait for an import to settle never ended")
		return false
	}
}

// A server that settled only counts once it imports again, after the import already settled.
func TestAnImportSettlesOnlyAfterTheServerWorksAgain(test *testing.T) {
	server := newFakeSettling()
	server.settled.Store(true)
	go func() {
		time.Sleep(50 * time.Millisecond)
		server.busy.Store(true)
		time.Sleep(50 * time.Millisecond)
		server.busy.Store(false)
	}()
	began := time.Now()
	if !waitOf(test, func() bool { return settled(context.Background(), server, false, time.Millisecond) }) {
		test.Fatal("the import did not settle")
	}
	if time.Since(began) < 100*time.Millisecond {
		test.Error("a server settled before it imported again counted at once")
	}
}

// The wait ends with the server, or when it is stopped, so it never outlives either.
func TestTheWaitForAnImportEndsWithTheServerOrWhenStopped(test *testing.T) {
	ended := newFakeSettling()
	close(ended.exited)
	if waitOf(test, func() bool { return settled(context.Background(), ended, true, time.Millisecond) }) {
		test.Error("a server that ended settled")
	}
	stop, cancel := context.WithCancel(context.Background())
	cancel()
	if waitOf(test, func() bool { return settled(stop, newFakeSettling(), true, time.Millisecond) }) {
		test.Error("a stopped wait settled")
	}
}

// A queue that runs each job at once (a test, a capture) starts no wait: it would hang the frame.
func TestASynchronousQueueStartsNoWaitForImports(test *testing.T) {
	fleet := New(Settings{}, &quietHost{}, work.New(true, func() {}), func() {})
	client := &languageserver.Client{Server: languageserver.Server{Import: languageserver.Import{OwnHome: true}}}
	waitOf(test, func() bool {
		fleet.afterImports("lampls", client, true)
		return true
	})
}
