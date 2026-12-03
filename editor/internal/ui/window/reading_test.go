package window

import (
	"slices"
	"testing"
	"time"

	"github.com/akrck02/go-ui/uitest"
)

// While the projects are read the status bar says how many, and once read it says nothing of it.
func TestTheStatusBarCountsTheProjectsBeingRead(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, ReadOnly: true})
	if !(application.workspace.Reading() > 0) {
		test.Fatal("a reader just opened on a repository is not reading it")
	}
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	if slices.Contains(window.Texts(), "reading 1…") {
		test.Errorf("once read, the status bar still says it reads: %v", window.Texts())
	}
	application.projects.refreshAll()
	window.Frames(1)
	if (application.workspace.Reading() > 0) && !slices.Contains(window.Texts(), "reading 1…") {
		test.Errorf("while the repository is read again, the status bar does not say so: %v", window.Texts())
	}
}

// waitUntilRead draws frames until no project is being read, for at most three seconds.
func waitUntilRead(test *testing.T, application *Window, window *uitest.Window) {
	test.Helper()
	for attempt := 0; attempt < 300 && (application.workspace.Reading() > 0); attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	window.Frames(1)
	if (application.workspace.Reading() > 0) || len(application.workspace.Projects) == 0 || !application.workspace.Projects[0].Loaded {
		test.Fatal("the repository was not read within three seconds")
	}
}

// A project read again keeps its branch and counts in sight, silently, until the new reading arrives.
func TestAProjectReadAgainKeepsItsBranchAndCountsUntilTheNewReadingArrives(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, ReadOnly: true})
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	read := application.workspace.Projects[0]
	added, removed := read.TotalCounts()
	asked := time.Now()
	application.projects.refresh(0)
	if reading := application.workspace.Reading(); reading != 0 {
		test.Errorf("one project read again counts %d in the status bar, want a silent reading", reading)
	}
	shown := application.workspace.Projects[0]
	if shownAdded, shownRemoved := shown.TotalCounts(); !shown.Loaded || shown.Branch != read.Branch || shownAdded != added || shownRemoved != removed {
		test.Errorf("while read again the project shows %q, loaded %v, +%d −%d; want %q, +%d −%d",
			shown.Branch, shown.Loaded, shownAdded, shownRemoved, read.Branch, added, removed)
	}
	for attempt := 0; attempt < 300 && application.workspace.Projects[0] == read; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	again := application.workspace.Projects[0]
	if again == read || again.ReadFrom.Before(asked) || again.StateStamp == "" {
		test.Errorf("the new reading did not take its place, began at %v before %v, or has no state stamp %q", again.ReadFrom, asked, again.StateStamp)
	}
	if !slices.Contains(window.Texts(), read.Branch) {
		test.Errorf("once read again the branch %q is not shown: %v", read.Branch, window.Texts())
	}
}
