package watch

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

// start is the time the bursts of these tests begin at.
var start = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// A checkout writes thousands of files in a few folders: once quiet, they are one batch, each folder once.
func TestABurstIsOneBatchOnceTheDiskIsQuiet(test *testing.T) {
	var gathered burst
	for step := range 100 {
		gathered.add([]string{"/lamp/src", "/lamp/docs"}[step%2], start.Add(time.Duration(step)*time.Millisecond))
	}
	last := start.Add(99 * time.Millisecond)
	if gathered.due(last.Add(quietTime - time.Millisecond)) {
		test.Fatal("the burst was told before the disk was quiet")
	}
	if !gathered.due(last.Add(quietTime)) {
		test.Fatal("the burst was not told once the disk was quiet")
	}
	batch := gathered.take(last.Add(quietTime))
	if !slices.Equal(batch.Folders, []string{"/lamp/src", "/lamp/docs"}) || !batch.Last.Equal(last) {
		test.Errorf("the batch is %v up to %v, want both folders up to %v", batch.Folders, batch.Last, last)
	}
	if gathered.due(last.Add(time.Hour)) {
		test.Error("a batch was told again with nothing new")
	}
}

// A build writing beside the sources never lets the disk be quiet: it is still told, once a second.
func TestADiskThatIsNeverQuietIsToldOnceASecond(test *testing.T) {
	var gathered burst
	told := 0
	for step := range 3500 {
		now := start.Add(time.Duration(step) * time.Millisecond)
		gathered.add("/lamp/src", now)
		if gathered.due(now) {
			gathered.take(now)
			told++
		}
	}
	if told != 3 {
		test.Errorf("three and a half busy seconds were told %d times, want 3", told)
	}
}

// pollWait bounds a failure: the tests wait on the channel, never for a fixed time.
const pollWait = 10 * time.Second

// A file written in a folder watched is told as a change of that folder; one in a folder not watched is not.
func TestAPollTellsAFolderWhereAFileWasWritten(test *testing.T) {
	watched, other := test.TempDir(), test.TempDir()
	poll := newPoll()
	poll.Watch([]string{watched})
	passAt(poll, start)
	write(test, filepath.Join(watched, "lamp.go"))
	write(test, filepath.Join(other, "lamp.go"))
	passAt(poll, start.Add(time.Second))
	poll.tell(start.Add(2 * time.Second))
	select {
	case batch := <-poll.Changed():
		if !slices.Equal(batch.Folders, []string{watched}) || !batch.Last.Equal(start.Add(time.Second)) {
			test.Errorf("the batch is %v up to %v, want only the folder watched", batch.Folders, batch.Last)
		}
	default:
		test.Fatal("nothing was told")
	}
}

// A git folder's index is rewritten in place, often at the same size: its new time is a change.
func TestAPollTellsAFileRewrittenAtTheSameSize(test *testing.T) {
	folder := test.TempDir()
	index := filepath.Join(folder, "index")
	write(test, index)
	poll := newPoll()
	poll.Watch([]string{folder})
	passAt(poll, start)
	if err := os.Chtimes(index, start.Add(time.Hour), start.Add(time.Hour)); err != nil {
		test.Fatal(err)
	}
	passAt(poll, start.Add(time.Second))
	poll.tell(start.Add(2 * time.Second))
	if len(poll.Changed()) != 1 {
		test.Error("a file rewritten at the same size was not told")
	}
}

// What is in a folder when it is first watched was there before: only what comes after is told.
func TestAPollTellsNothingOfWhatAFolderHeldBeforeItWasWatched(test *testing.T) {
	folder := test.TempDir()
	write(test, filepath.Join(folder, "lamp.go"))
	poll := newPoll()
	poll.Watch([]string{folder})
	passAt(poll, start)
	passAt(poll, start.Add(time.Second))
	poll.tell(start.Add(2 * time.Second))
	if len(poll.Changed()) != 0 {
		test.Error("a folder was told changed though nothing changed in it")
	}
}

// Running on its own, a poll tells a change, and Close ends it.
func TestARunningPollTellsAChangeAndStopsOnClose(test *testing.T) {
	folder := test.TempDir()
	poll := newPoll()
	poll.Watch([]string{folder})
	poll.pass() // read before the write, so its first pass of its own sees it
	write(test, filepath.Join(folder, "lamp.go"))
	go poll.run()
	select {
	case batch := <-poll.Changed():
		if !slices.Equal(batch.Folders, []string{folder}) {
			test.Errorf("the batch is %v, want %s", batch.Folders, folder)
		}
	case <-time.After(pollWait):
		test.Fatal("the change was not told")
	}
	poll.Close()
	for range poll.Changed() {
	}
}

// passAt makes a pass whose folders the poll's clock says were read at now.
func passAt(poll *Poll, now time.Time) {
	poll.clock = func() time.Time { return now }
	poll.pass()
}

// write makes a file with a line in it.
func write(test *testing.T, path string) {
	test.Helper()
	if err := os.WriteFile(path, []byte("lamp\n"), 0o644); err != nil {
		test.Fatal(err)
	}
}

// The window's tests drive a Fake as a disk would drive a Poll: what it watches, what it tells, its end.
func TestAFakeWatcherTellsWhatTheTestSays(test *testing.T) {
	var watcher Watcher = NewFake()
	fake := watcher.(*Fake)
	watcher.Watch([]string{"/lamp/src"})
	if !slices.Equal(fake.Watched(), []string{"/lamp/src"}) {
		test.Errorf("the fake watches %v, want /lamp/src", fake.Watched())
	}
	fake.Tell(Batch{Folders: []string{"/lamp/src"}, Last: start})
	if batch := <-watcher.Changed(); !slices.Equal(batch.Folders, []string{"/lamp/src"}) {
		test.Errorf("the fake told %v", batch.Folders)
	}
	watcher.Close()
	watcher.Close()
	if _, open := <-watcher.Changed(); open {
		test.Error("Changed is still open after Close")
	}
}

// A watcher never waits on whoever reads it: two batches told before one is read join, and a
// batch told after Close is dropped, as a Poll does.
func TestAFakeWatcherGathersBatchesUnreadAndNeverWaits(test *testing.T) {
	fake := NewFake()
	fake.Tell(Batch{Folders: []string{"/lamp/src"}, Last: start.Add(time.Second)})
	fake.Tell(Batch{Folders: []string{"/lamp/docs", "/lamp/src"}, Last: start})
	batch := <-fake.Changed()
	if !slices.Equal(batch.Folders, []string{"/lamp/docs", "/lamp/src"}) || !batch.Last.Equal(start.Add(time.Second)) {
		test.Errorf("the batches unread joined as %v up to %v, want both folders once up to the later time", batch.Folders, batch.Last)
	}
	fake.Close()
	fake.Tell(Batch{Folders: []string{"/lamp/src"}, Last: start})
	if _, open := <-fake.Changed(); open {
		test.Error("a batch was told after Close")
	}
}

// largeTreeFolders and largeTreeFilesPerFolder make a tree of 20,000 files, a large repository.
const (
	largeTreeFolders        = 1000
	largeTreeFilesPerFolder = 20
)

// One pass over a large repository's folders, to check a poll stays near 1 % of a core:
// it waits pollCostTimes a pass's cost between passes.
func BenchmarkAPollPassOverALargeTree(benchmark *testing.B) {
	root := benchmark.TempDir()
	var folders []string
	for folderIndex := range largeTreeFolders {
		folder := filepath.Join(root, "folder"+strconv.Itoa(folderIndex))
		if err := os.Mkdir(folder, 0o755); err != nil {
			benchmark.Fatal(err)
		}
		for fileIndex := range largeTreeFilesPerFolder {
			if err := os.WriteFile(filepath.Join(folder, strconv.Itoa(fileIndex)+".go"), []byte("lamp\n"), 0o644); err != nil {
				benchmark.Fatal(err)
			}
		}
		folders = append(folders, folder)
	}
	poll := newPoll()
	poll.Watch(folders)
	benchmark.ReportAllocs()
	for benchmark.Loop() {
		poll.pass()
	}
}
