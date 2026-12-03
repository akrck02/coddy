package watch

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// A folder removed, then made again, is told each time, as what was read from it is gone, then back.
func TestAFolderRemovedAndMadeAgainIsToldEachTime(test *testing.T) {
	folder := filepath.Join(test.TempDir(), "src")
	if err := os.Mkdir(folder, 0o755); err != nil {
		test.Fatal(err)
	}
	write(test, filepath.Join(folder, "lamp.go"))
	poll := newPoll()
	poll.Watch([]string{folder})
	poll.pass(start)
	if err := os.RemoveAll(folder); err != nil {
		test.Fatal(err)
	}
	poll.pass(start.Add(time.Second))
	poll.tell(start.Add(2 * time.Second))
	if len(poll.Changed()) != 1 {
		test.Fatal("a folder removed was not told")
	}
	<-poll.Changed()
	if err := os.Mkdir(folder, 0o755); err != nil {
		test.Fatal(err)
	}
	write(test, filepath.Join(folder, "lamp.go"))
	poll.pass(start.Add(3 * time.Second))
	poll.tell(start.Add(4 * time.Second))
	if len(poll.Changed()) != 1 {
		test.Error("a folder made again was not told")
	}
}

// Nobody may read the batches for a while (the window draws no frame): the poll never waits for
// them, and what changed meanwhile joins the next batch, each folder once.
func TestChangesHeardWhileABatchIsUnreadJoinTheNextOne(test *testing.T) {
	first, second := test.TempDir(), test.TempDir()
	poll := newPoll()
	poll.Watch([]string{first, second})
	poll.pass(start)
	write(test, filepath.Join(first, "lamp.go"))
	poll.pass(start.Add(time.Second))
	poll.tell(start.Add(2 * time.Second)) // fills Changed
	write(test, filepath.Join(second, "lamp.go"))
	write(test, filepath.Join(first, "beam.go"))
	told := make(chan struct{})
	go func() {
		poll.pass(start.Add(3 * time.Second))
		poll.tell(start.Add(4 * time.Second))
		close(told)
	}()
	select {
	case <-told:
	case <-time.After(pollWait):
		test.Fatal("the poll waited for its batch to be read")
	}
	if batch := <-poll.Changed(); !slices.Equal(batch.Folders, []string{first}) {
		test.Errorf("the first batch is %v, want %s", batch.Folders, first)
	}
	poll.tell(start.Add(5 * time.Second))
	batch := <-poll.Changed()
	slices.Sort(batch.Folders)
	want := []string{first, second}
	slices.Sort(want)
	if !slices.Equal(batch.Folders, want) || !batch.Last.Equal(start.Add(3*time.Second)) {
		test.Errorf("the next batch is %v up to %v, want both folders up to the third pass", batch.Folders, batch.Last)
	}
}

// A folder no longer watched is not read again, so what changes in it is never told.
func TestAFolderNoLongerWatchedIsNotTold(test *testing.T) {
	kept, forgotten := test.TempDir(), test.TempDir()
	poll := newPoll()
	poll.Watch([]string{kept, forgotten})
	poll.pass(start)
	poll.Watch([]string{kept})
	write(test, filepath.Join(forgotten, "lamp.go"))
	poll.pass(start.Add(time.Second))
	poll.tell(start.Add(2 * time.Second))
	if len(poll.Changed()) != 0 {
		test.Errorf("a folder forgotten was told: %v", (<-poll.Changed()).Folders)
	}
}
