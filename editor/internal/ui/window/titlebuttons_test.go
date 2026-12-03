package window

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/input"
)

// The fold of the unchanged lines is offered while the changes show, and not over the whole file,
// which folds nothing.
func TestTheFoldIsOfferedOnTheChangesAndNotOnTheWholeFile(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true,
		Open: "lighthouse/src/lamp.go"})
	window := newWindow(test, application)
	press(window, input.Key2, input.KeySuper)
	application.viewer.SetMode(viewer.DiffView)
	window.Frames(2)
	offersFold := func() bool {
		return slices.Contains(window.Texts(), "Fold") || slices.Contains(window.Texts(), "Expand")
	}
	if !offersFold() {
		test.Fatalf("the changes of lamp.go in the review offer no fold: %v", window.Texts())
	}
	application.viewer.SetMode(viewer.FileView)
	window.Frames(2)
	if offersFold() {
		test.Errorf("the whole file still offers to fold: %v", window.Texts())
	}
}
