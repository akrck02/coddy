package window

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/watch"
)

// A build writing into a folder git ignores, as javac -d out or Gradle's build/ do (folders of
// folders, then classes), reads the project again once when the folder appears, and not again for
// each folder the build makes inside it: nothing there is listed.
func TestABuildWritingIntoAnIgnoredFolderReadsTheProjectAtMostTwice(test *testing.T) {
	folder := makeRepository(test)
	root := filepath.Join(folder, "lighthouse")
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("out/\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, ReadOnly: true, Watcher: watch.New()})
	defer application.Closed()
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	for attempt := 0; attempt < 100 && len(application.projects.watching.folders) == 0; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	time.Sleep(100 * time.Millisecond) // the watcher's goroutine is asked for the folders after they are known
	readings, seen := 0, application.workspace.Projects[0]
	count := func() {
		window.Frames(1)
		if now := application.workspace.Projects[0]; now != seen {
			readings, seen = readings+1, now
		}
	}
	for step := range 40 { // four seconds of a build making a package after another
		classes := filepath.Join(root, "out", "classes", "lamp"+strconv.Itoa(step))
		if err := os.MkdirAll(classes, 0o755); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(classes, "Lamp.class"), []byte("class\n"), 0o644); err != nil {
			test.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
		count()
	}
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		count()
	}
	if readings > 2 {
		test.Errorf("a build writing into the ignored out/ read the project %d times", readings)
	}
}

// A new folder git does not track yet may hold its own build: its .gitignore leaves out/ out, and a
// build writing there reads the project again no more than a build in a tracked folder does.
func TestABuildInsideAnUntrackedFolderReadsTheProjectAtMostTwice(test *testing.T) {
	folder := makeRepository(test)
	root := filepath.Join(folder, "lighthouse")
	tools := filepath.Join(root, "tools")
	if err := os.Mkdir(tools, 0o755); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, ".gitignore"), []byte("out/\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "lens.go"), []byte("package tools\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, ReadOnly: true, Watcher: watch.New()})
	defer application.Closed()
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	for attempt := 0; attempt < 100 && len(application.projects.watching.folders) == 0; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	time.Sleep(100 * time.Millisecond) // the watcher's goroutine is asked for the folders after they are known
	readings, seen := 0, application.workspace.Projects[0]
	count := func() {
		window.Frames(1)
		if now := application.workspace.Projects[0]; now != seen {
			readings, seen = readings+1, now
		}
	}
	for step := range 40 { // four seconds of a build making a package after another
		classes := filepath.Join(tools, "out", "classes", "lamp"+strconv.Itoa(step))
		if err := os.MkdirAll(classes, 0o755); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(classes, "Lamp.class"), []byte("class\n"), 0o644); err != nil {
			test.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
		count()
	}
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		count()
	}
	if readings > 2 {
		test.Errorf("a build writing into the untracked tools/ ignored out/ read the project %d times", readings)
	}
}
