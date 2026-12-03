package window

import (
	"slices"
	"testing"
)

// ⌘R reads every project again in place: the frame drawn while it reads still shows the branch,
// beside the status bar's count of the readings.
func TestEveryProjectReadAgainStaysInSightWhileCounted(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, ReadOnly: true})
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	branch := application.workspace.Projects[0].Branch
	application.projects.refreshAll()
	window.Frames(1)
	if application.workspace.Reading() == 0 {
		test.Skip("the reading ended before the frame: nothing to see")
	}
	if shown := window.Texts(); !slices.Contains(shown, branch) || !slices.Contains(shown, "reading 1…") {
		test.Errorf("while every project is read again the window shows %q, want the branch %q and the count", shown, branch)
	}
}

// A silent reading that replaces a counted one still ends the count: the status bar never says it
// reads for ever, as when a save follows ⌘R at once.
func TestACountedReadingReplacedBySilentOneStillEndsTheCount(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, ReadOnly: true})
	window := newWindow(test, application)
	waitUntilRead(test, application, window)
	application.projects.refreshAll()
	application.projects.refresh(0)
	if !framesUntil(window, func() bool { return application.workspace.Reading() == 0 }) {
		test.Errorf("the status bar still counts %d readings", application.workspace.Reading())
	}
	if slices.Contains(window.Texts(), "reading 1…") {
		test.Errorf("once read, the window shows %q", window.Texts())
	}
}
