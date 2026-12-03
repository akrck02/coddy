package watch

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// startInotify starts an inotify watcher that the test closes when it ends.
func startInotify(test testing.TB) *inotify {
	test.Helper()
	watcher, err := newInotify()
	if err != nil {
		test.Fatal(err)
	}
	test.Cleanup(func() { watcher.Close() })
	return watcher
}

// waitForFolder reads batches until one holds the folder; pollWait only bounds a failure.
func waitForFolder(test *testing.T, watcher Watcher, folder string) {
	test.Helper()
	deadline := time.After(pollWait)
	for {
		select {
		case batch := <-watcher.Changed():
			if slices.Contains(batch.Folders, folder) {
				return
			}
		case <-deadline:
			test.Fatalf("no batch told %s", folder)
		}
	}
}

// A file written in a folder watched is told by the kernel, with no pass over the disk.
func TestInotifyTellsAFolderWhereAFileWasWritten(test *testing.T) {
	watched := test.TempDir()
	watcher := startInotify(test)
	if err := watcher.Watch([]string{watched}); err != nil {
		test.Fatal(err)
	}
	write(test, filepath.Join(watched, "lamp.go"))
	waitForFolder(test, watcher, watched)
}

// A folder made inside one watched is watched at once, with the folders made inside it before
// their watch could be, and told, so what was written in them then is read once.
func TestAFolderMadeInsideAWatchedOneIsWatchedAtOnce(test *testing.T) {
	root := test.TempDir()
	watcher := startInotify(test)
	if err := watcher.Watch([]string{root}); err != nil {
		test.Fatal(err)
	}
	innermost := filepath.Join(root, "drafts", "lamps", "brass")
	if err := os.MkdirAll(innermost, 0o755); err != nil {
		test.Fatal(err)
	}
	write(test, filepath.Join(innermost, "first.go"))
	waitForFolder(test, watcher, innermost)
	watcher.lock.Lock()
	_, watched := watcher.byFolder[innermost]
	watcher.lock.Unlock()
	if !watched {
		test.Fatalf("%s was told but not watched", innermost)
	}
	write(test, filepath.Join(innermost, "second.go"))
	waitForFolder(test, watcher, innermost)
}

// When the kernel's queue overflows it cannot say what changed: every folder watched is told.
func TestAnOverflowTellsEveryFolderWatched(test *testing.T) {
	first, second := test.TempDir(), test.TempDir()
	watcher := startInotify(test)
	if err := watcher.Watch([]string{first, second}); err != nil {
		test.Fatal(err)
	}
	overflow := make([]byte, syscall.SizeofInotifyEvent)
	binary.NativeEndian.PutUint32(overflow[0:], ^uint32(0)) // the kernel's overflow has no watch
	binary.NativeEndian.PutUint32(overflow[4:], syscall.IN_Q_OVERFLOW)
	watcher.lock.Lock()
	watcher.handle(overflow, start)
	gathered := slices.Sorted(slices.Values(watcher.gathered.folders))
	watcher.lock.Unlock()
	if want := slices.Sorted(slices.Values([]string{first, second})); !slices.Equal(gathered, want) {
		test.Errorf("an overflow gathered %v, want %v", gathered, want)
	}
}

// Where the kernel allows no more watches, the folders left are polled, and what the poll tells
// comes through the watcher.
func TestFoldersBeyondTheKernelsWatchesArePolled(test *testing.T) {
	watched, beyond := test.TempDir(), test.TempDir()
	watcher := startInotify(test)
	watcher.addWatch = func(instance int, path string, mask uint32) (int, error) {
		if path == beyond {
			return 0, syscall.ENOSPC
		}
		return syscall.InotifyAddWatch(instance, path, mask)
	}
	if err := watcher.Watch([]string{watched, beyond}); err != nil {
		test.Fatal(err)
	}
	watcher.lock.Lock()
	polled, fallback := watcher.polled, watcher.fallback
	watcher.lock.Unlock()
	if !slices.Equal(polled, []string{beyond}) || fallback == nil {
		test.Fatalf("the folders polled are %v, want only %s", polled, beyond)
	}
	fallback.changed <- Batch{Folders: []string{beyond}, Last: start} // as a pass would tell it
	waitForFolder(test, watcher, beyond)
}

// Watch keeps only the folders it is given: the others, made inside or not, are forgotten.
func TestWatchingOtherFoldersForgetsTheFirst(test *testing.T) {
	first, second := test.TempDir(), test.TempDir()
	watcher := startInotify(test)
	for _, folders := range [][]string{{first}, {second}} {
		if err := watcher.Watch(folders); err != nil {
			test.Fatal(err)
		}
	}
	watcher.lock.Lock()
	defer watcher.lock.Unlock()
	if _, kept := watcher.byFolder[first]; kept || len(watcher.byFolder) != 1 || len(watcher.byWatch) != 1 {
		test.Errorf("after watching %s, the watches are %v", second, watcher.byFolder)
	}
}

// Close ends every goroutine and closes Changed; closing again does nothing.
func TestClosingInotifyClosesChanged(test *testing.T) {
	watcher, err := newInotify()
	if err != nil {
		test.Fatal(err)
	}
	watcher.Watch([]string{test.TempDir()})
	watcher.Close()
	watcher.Close()
	if _, open := <-watcher.Changed(); open {
		test.Error("Changed is still open after Close")
	}
}

// What watching a repository's folders costs, for the tree sizes of the plan's probes: 5,000
// files in 500 folders, 50,000 in 2,000. One watch per folder, whatever the files.
func BenchmarkWatchingTheFoldersOfATree(benchmark *testing.B) {
	for _, size := range []struct{ folders, filesPerFolder int }{{500, 10}, {2000, 25}} {
		name := strconv.Itoa(size.folders*size.filesPerFolder) + " files"
		benchmark.Run(name, func(benchmark *testing.B) {
			folders := makeTree(benchmark, size.folders, size.filesPerFolder)
			benchmark.ReportAllocs()
			for benchmark.Loop() {
				watcher := startInotify(benchmark)
				if err := watcher.Watch(folders); err != nil {
					benchmark.Fatal(err)
				}
				watcher.Close()
			}
		})
	}
}

// makeTree makes folders of files, and gives the folders.
func makeTree(test testing.TB, folderCount, filesPerFolder int) []string {
	root := test.TempDir()
	folders := make([]string, 0, folderCount)
	for folderIndex := range folderCount {
		folder := filepath.Join(root, "folder"+strconv.Itoa(folderIndex))
		if err := os.Mkdir(folder, 0o755); err != nil {
			test.Fatal(err)
		}
		for fileIndex := range filesPerFolder {
			if err := os.WriteFile(filepath.Join(folder, strconv.Itoa(fileIndex)+".go"), []byte("lamp\n"), 0o644); err != nil {
				test.Fatal(err)
			}
		}
		folders = append(folders, folder)
	}
	return folders
}

// A folder moved in from outside is watched as one made there, with the folders inside it.
func TestAFolderMovedInIsWatchedWithItsFolders(test *testing.T) {
	root, outside := test.TempDir(), test.TempDir()
	inner := filepath.Join(outside, "drafts", "brass")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		test.Fatal(err)
	}
	watcher := startInotify(test)
	if err := watcher.Watch([]string{root}); err != nil {
		test.Fatal(err)
	}
	if err := os.Rename(filepath.Join(outside, "drafts"), filepath.Join(root, "drafts")); err != nil {
		test.Fatal(err)
	}
	movedInner := filepath.Join(root, "drafts", "brass")
	waitForFolder(test, watcher, movedInner)
	write(test, filepath.Join(movedInner, "lamp.go"))
	waitForFolder(test, watcher, movedInner)
}

// A folder moved away is forgotten under its old name, the folders inside it too, and watched
// under its new one.
func TestAFolderMovedAwayIsForgottenUnderItsOldName(test *testing.T) {
	root := test.TempDir()
	drafts := filepath.Join(root, "drafts")
	if err := os.MkdirAll(filepath.Join(drafts, "brass"), 0o755); err != nil {
		test.Fatal(err)
	}
	watcher := startInotify(test)
	if err := watcher.Watch([]string{root, drafts, filepath.Join(drafts, "brass")}); err != nil {
		test.Fatal(err)
	}
	notes := filepath.Join(root, "notes")
	if err := os.Rename(drafts, notes); err != nil {
		test.Fatal(err)
	}
	waitForFolder(test, watcher, root)
	watcher.lock.Lock()
	defer watcher.lock.Unlock()
	for _, folder := range []string{drafts, filepath.Join(drafts, "brass")} {
		if _, kept := watcher.byFolder[folder]; kept {
			test.Errorf("%s is still watched after it moved away", folder)
		}
	}
	for _, folder := range []string{notes, filepath.Join(notes, "brass")} {
		if _, watched := watcher.byFolder[folder]; !watched {
			test.Errorf("%s is not watched after the folder moved there", folder)
		}
	}
}

// A list read before a folder was made cannot name it: a Watch with that list keeps the folder's
// watch, until it is older than newFolderGrace and a list has had time to leave it out on purpose.
func TestAWatchWithAnOlderListKeepsAFolderJustMade(test *testing.T) {
	root := test.TempDir()
	watcher := startInotify(test)
	if err := watcher.Watch([]string{root}); err != nil {
		test.Fatal(err)
	}
	drafts := filepath.Join(root, "drafts")
	if err := os.Mkdir(drafts, 0o755); err != nil {
		test.Fatal(err)
	}
	waitForFolder(test, watcher, drafts)
	if err := watcher.Watch([]string{root}); err != nil {
		test.Fatal(err)
	}
	write(test, filepath.Join(drafts, "lamp.go"))
	waitForFolder(test, watcher, drafts)
	watcher.lock.Lock()
	watcher.clock = func() time.Time { return time.Now().Add(newFolderGrace) }
	watcher.lock.Unlock()
	if err := watcher.Watch([]string{root}); err != nil {
		test.Fatal(err)
	}
	watcher.lock.Lock()
	defer watcher.lock.Unlock()
	if _, kept := watcher.byFolder[drafts]; kept {
		test.Errorf("%s is still watched past newFolderGrace, left out of the list", drafts)
	}
}
