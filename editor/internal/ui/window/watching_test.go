package window

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/watch"
)

// A batch reads again the projects whose folders it names, as each registered them, unless the
// project already read them, or only its state changed and the stamp says its own reads did it.
func TestABatchReadsAgainOnlyTheProjectsItChanged(test *testing.T) {
	read := time.Date(2026, 12, 3, 21, 0, 0, 0, time.UTC)
	before, after := read.Add(-time.Second), read.Add(time.Second)
	common, own := "/code/main/.git", "/code/main/.git/worktrees/tower"
	refs := "/code/main/.git/refs/heads/feature"
	main := watchedProject{folders: map[string]bool{"/code/main": true, "/code/main/src": true},
		stateFolders: []string{common, refs}, readFrom: read, stateStamp: "main as read"}
	tower := watchedProject{folders: map[string]bool{"/code/tower": true, "/code/tower/src": true},
		stateFolders: []string{own, common, refs}, readFrom: read, stateStamp: "tower as read"}
	readingTower := tower
	readingTower.reading = true
	for _, check := range []struct {
		name     string
		projects []watchedProject
		batch    watch.Batch
		stamps   []string // each project's state now
		refresh  []int
		wait     []int
	}{
		{"a file of the tree changed", []watchedProject{main, tower}, watch.Batch{Folders: []string{"/code/main/src"}, Last: after}, nil, []int{0}, nil},
		{"a worktree's own index changed", []watchedProject{main, tower}, watch.Batch{Folders: []string{own}, Last: after}, []string{"main as read", "tower staged"}, []int{1}, nil},
		{"a branch moved in the common refs", []watchedProject{main, tower}, watch.Batch{Folders: []string{refs}, Last: after}, []string{"main moved", "tower moved"}, []int{0, 1}, nil},
		{"a batch older than the reading", []watchedProject{main, tower}, watch.Batch{Folders: []string{"/code/main/src", own}, Last: before}, nil, nil, nil},
		{"the state as the reading left it", []watchedProject{main}, watch.Batch{Folders: []string{common}, Last: after}, []string{"main as read"}, nil, nil},
		{"the state written since", []watchedProject{main}, watch.Batch{Folders: []string{common}, Last: after}, []string{"main staged"}, []int{0}, nil},
		{"a state stamp unknown", []watchedProject{{folders: main.folders, stateFolders: main.stateFolders, readFrom: read}}, watch.Batch{Folders: []string{common}, Last: after}, []string{""}, []int{0}, nil},
		{"the tree and the state as read", []watchedProject{main}, watch.Batch{Folders: []string{common, "/code/main"}, Last: after}, []string{"main as read"}, []int{0}, nil},
		{"a change during a reading begun before it", []watchedProject{main, readingTower}, watch.Batch{Folders: []string{"/code/tower/src"}, Last: after}, nil, nil, []int{1}},
		{"a folder no project registered", []watchedProject{main, tower}, watch.Batch{Folders: []string{"/code/main/out", "/elsewhere"}, Last: after}, nil, nil, nil},
		{"many folders of one project", []watchedProject{main}, watch.Batch{Folders: []string{"/code/main", "/code/main/src", common}, Last: after}, []string{"main as read"}, []int{0}, nil},
	} {
		stampNow := func(index int) string { return check.stamps[index] }
		refresh, wait := whatChanged(check.projects, check.batch, stampNow)
		if fmt.Sprint(refresh) != fmt.Sprint(check.refresh) || fmt.Sprint(wait) != fmt.Sprint(check.wait) {
			test.Errorf("%s: reads again %v and holds %v, want %v and %v", check.name, refresh, wait, check.refresh, check.wait)
		}
	}
}

// A folder holding only folders, as Java's packages, is watched, so a package made in it is
// heard; a folder git neither tracks nor ignores is watched with those inside it, even empty; a
// folder git ignores, as a build's output, is not, nor anything inside it.
func TestTheFoldersWatchedAreThoseOfTheListedFilesUpToTheRootAndTheUntrackedOnes(test *testing.T) {
	root := test.TempDir()
	for _, folder := range []string{"src/main/java/com/lamp", "src/drafts/deep", "out/classes/lamp"} {
		if err := os.MkdirAll(filepath.Join(root, folder), 0o755); err != nil {
			test.Fatal(err)
		}
	}
	read := &project.Project{Path: root, Files: []string{"src/main/java/com/lamp/Lamp.java"}}
	folders := watchedFolders(read, []string{"src/drafts"})
	for _, wanted := range []string{"", "src", "src/main", "src/main/java", "src/main/java/com", "src/main/java/com/lamp", "src/drafts", "src/drafts/deep"} {
		if !folders[filepath.Join(root, wanted)] {
			test.Errorf("%q is not watched", wanted)
		}
	}
	for _, unwanted := range []string{"out", "out/classes", "out/classes/lamp"} {
		if folders[filepath.Join(root, unwanted)] {
			test.Errorf("%q, which git ignores, is watched", unwanted)
		}
	}
}

// A reading that arrives after the window closed asks nothing of the watcher, which is closed.
func TestAReadingArrivingAfterTheWindowClosedWatchesNothing(test *testing.T) {
	fake := watch.NewFake()
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true, Watcher: fake})
	newWindow(test, application)
	application.Closed()
	application.projects.refresh(0)
	application.Closed()
	if !application.projects.watching.closed {
		test.Error("the window closed, but its watching is not")
	}
}

// Saving a file reads its project once: the batch of the save is older than the save's reading.
func TestSavingReadsTheProjectOnce(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/keeper.go", Watcher: watch.NewFake()})
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	application.viewer.SetMode(viewer.FileView)
	typeText(window, "// ")
	path := filepath.Join(application.workspace.Projects[0].Path, "src", "keeper.go")
	saved := time.Now()
	if !application.edits.save() {
		test.Fatal("the file was not saved")
	}
	read := application.workspace.Projects[0]
	application.projects.changedOnDisk(watch.Batch{Folders: []string{filepath.Dir(path)}, Last: saved})
	window.Frames(1)
	if application.workspace.Projects[0] != read {
		test.Error("the save's own change read the project a second time")
	}
}

// A file touched with its text unchanged reads its project once, though that reading's git diff
// rewrites the index: the index's change is the reading's own.
func TestAFileTouchedReadsTheProjectOnce(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true, Watcher: watch.NewFake()})
	window := newWindow(test, application)
	first := application.workspace.Projects[0]
	lamp := filepath.Join(first.Path, "src", "lamp.go")
	anHourAgo := time.Now().Add(-time.Hour)
	if err := os.Chtimes(lamp, anHourAgo, anHourAgo); err != nil {
		test.Fatal(err)
	}
	application.projects.changedOnDisk(watch.Batch{Folders: []string{filepath.Dir(lamp)}, Last: time.Now()})
	touched := application.workspace.Projects[0]
	if touched == first {
		test.Fatal("a file touched did not read its project again")
	}
	application.projects.changedOnDisk(watch.Batch{Folders: touched.StateFolders, Last: time.Now()})
	window.Frames(1)
	if application.workspace.Projects[0] != touched {
		test.Error("the index the reading rewrote read the project a second time")
	}
}

// A change heard while the project is read waits for that reading, then reads it again.
func TestAChangeHeardWhileReadingWaitsForTheReading(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, ReadOnly: true, Watcher: watch.NewFake()})
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	read := application.workspace.Projects[0]
	application.projects.refresh(0)
	// a change made while the reading runs, after it read the folder: a moment after it began
	duringTheReading := time.Now().Add(time.Second)
	application.projects.changedOnDisk(watch.Batch{Folders: []string{filepath.Join(read.Path, "src")}, Last: duringTheReading})
	readings := []*project.Project{read}
	for attempt := 0; attempt < 300 && len(readings) < 3; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
		if shown := application.workspace.Projects[0]; shown != readings[len(readings)-1] {
			readings = append(readings, shown)
		}
	}
	if len(readings) != 3 {
		test.Errorf("the reading and the change heard during it read the project %d times, want 2", len(readings)-1)
	}
}

// A commit in a worktree moves its branch in the common git folder: the worktree reads it.
func TestACommitInAWorktreeShowsItsCommitsAhead(test *testing.T) {
	main := filepath.Join(makeRepository(test), "lighthouse")
	tower := filepath.Join(test.TempDir(), "tower")
	gitIn := func(folder string, arguments ...string) {
		command := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, arguments...)...)
		command.Dir = folder
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
	}
	gitIn(main, "worktree", "add", "-q", "-b", "feature/tower", tower, "main")
	application := newReader(Settings{Folders: []string{tower}, Synchronous: true, ReadOnly: true, Watcher: watch.NewFake()})
	newWindow(test, application)
	if ahead := application.workspace.Projects[0].Ahead; ahead != 0 {
		test.Fatalf("a new worktree is %d commits ahead", ahead)
	}
	gitIn(tower, "commit", "-q", "--allow-empty", "-m", "tower")
	refs := filepath.Join(main, ".git", "refs", "heads", "feature")
	application.projects.changedOnDisk(watch.Batch{Folders: []string{refs}, Last: time.Now()})
	if ahead := application.workspace.Projects[0].Ahead; ahead != 1 {
		test.Errorf("after a commit in the worktree it is %d commits ahead, want 1", ahead)
	}
}

// The watcher is asked for each project's folders, and a batch it tells reads the project again.
func TestTheWatcherHearsTheProjectsFolders(test *testing.T) {
	fake := watch.NewFake()
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true, Watcher: fake})
	window := newWindow(test, application)
	read := application.workspace.Projects[0]
	source := filepath.Join(read.Path, "src")
	for attempt := 0; attempt < 300 && !slices.Contains(fake.Watched(), source); attempt++ {
		time.Sleep(10 * time.Millisecond)
	}
	if watched := fake.Watched(); !slices.Contains(watched, source) || !slices.Contains(watched, read.StateFolders[0]) {
		test.Fatalf("the watcher watches %v, without the sources or the state", watched)
	}
	fake.Tell(watch.Batch{Folders: []string{source}, Last: time.Now()})
	for attempt := 0; attempt < 300 && application.workspace.Projects[0] == read; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	if application.workspace.Projects[0] == read {
		test.Error("a batch the watcher told did not read the project again")
	}
	application.Closed()
}

// A file written on disk by another program shows its change, heard through the system's watcher.
func TestAFileWrittenOnDiskShowsAsChanged(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, ReadOnly: true, Watcher: watch.New()})
	defer application.Closed()
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	keeper := filepath.Join(application.workspace.Projects[0].Path, "src", "keeper.go")
	for attempt := 0; attempt < 100 && len(application.projects.watching.folders) == 0; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	time.Sleep(100 * time.Millisecond) // the watcher's goroutine is asked for the folders after they are known
	if err := os.WriteFile(keeper, []byte("package lamp\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	for attempt := 0; attempt < 500; attempt++ {
		if _, changed := application.workspace.Projects[0].ChangeOf("src/keeper.go"); changed {
			return
		}
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	test.Error("a file written on disk did not show as changed within five seconds")
}
