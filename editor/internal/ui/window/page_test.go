package window

import (
	"slices"
	"testing"

	"github.com/akrck02/go-renderer/input"
)

// With no file open, the review shows its overview of the changes in the file's place, and the
// files mode does not.
func TestWithNoFileOpenTheReviewShowsItsOverviewAndTheFilesModeDoesNot(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true})
	window := newWindow(test, application)
	window.Frames(2)
	overview := "3 changed files in 1 projects · 0 viewed"
	if slices.Contains(window.Texts(), overview) {
		test.Fatal("the files mode shows the review's overview")
	}
	press(window, input.Key2, input.KeySuper)
	window.Frames(2)
	if !slices.Contains(window.Texts(), overview) {
		test.Fatalf("the review shows no overview with no file open: %v", window.Texts())
	}
	press(window, input.Key1, input.KeySuper)
	window.Frames(2)
	if slices.Contains(window.Texts(), overview) {
		test.Error("back in the files mode, the review's overview still shows")
	}
}
