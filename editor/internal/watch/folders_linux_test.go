package watch

import (
	"os"
	"path/filepath"
	"testing"
)

// A folder removed and made again is watched again: what is written in it afterwards is told.
func TestAFolderRemovedAndMadeAgainIsWatchedAgain(test *testing.T) {
	root := test.TempDir()
	drafts := filepath.Join(root, "drafts")
	if err := os.Mkdir(drafts, 0o755); err != nil {
		test.Fatal(err)
	}
	watcher := startInotify(test)
	if err := watcher.Watch([]string{root, drafts}); err != nil {
		test.Fatal(err)
	}
	if err := os.RemoveAll(drafts); err != nil {
		test.Fatal(err)
	}
	if err := os.Mkdir(drafts, 0o755); err != nil {
		test.Fatal(err)
	}
	waitForFolder(test, watcher, root)
	write(test, filepath.Join(drafts, "lamp.go"))
	waitForFolder(test, watcher, drafts)
}

// Closing while a burst is being heard ends every goroutine and closes Changed, without a panic.
func TestClosingInotifyDuringABurstEnds(test *testing.T) {
	root := test.TempDir()
	watcher, err := newInotify()
	if err != nil {
		test.Fatal(err)
	}
	if err := watcher.Watch([]string{root}); err != nil {
		test.Fatal(err)
	}
	writing := make(chan struct{})
	go func() {
		defer close(writing)
		for index := range 2000 {
			_ = os.WriteFile(filepath.Join(root, "lamp"+string(rune('a'+index%26))), []byte("on\n"), 0o644) // a write lost to the test's end changes nothing
		}
	}()
	watcher.Close()
	for range watcher.Changed() {
	}
	<-writing
}
