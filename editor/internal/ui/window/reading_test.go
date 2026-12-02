package window

import (
	"slices"
	"testing"
	"time"
)

// While the projects are read the status bar says how many, and once read it says nothing of it.
func TestTheStatusBarCountsTheProjectsBeingRead(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, ReadOnly: true})
	if !(application.workspace.Reading() > 0) {
		test.Fatal("a reader just opened on a repository is not reading it")
	}
	window := newWindow(test, application)
	for attempt := 0; attempt < 300 && (application.workspace.Reading() > 0); attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	window.Frames(1)
	if (application.workspace.Reading() > 0) || len(application.workspace.Projects) == 0 || !application.workspace.Projects[0].Loaded {
		test.Fatal("the repository was not read within three seconds")
	}
	if slices.Contains(window.Texts(), "reading 1…") {
		test.Errorf("once read, the status bar still says it reads: %v", window.Texts())
	}
	application.projects.reload(0)
	window.Frames(1)
	if (application.workspace.Reading() > 0) && !slices.Contains(window.Texts(), "reading 1…") {
		test.Errorf("while the repository is read again, the status bar does not say so: %v", window.Texts())
	}
}
