package window

import (
	"slices"
	"testing"

	"github.com/akrck02/go-renderer/draw2d"
)

// Its status, its added and removed lines, and the marks in its gutter and scroll bar all hide.
func TestHidingGitsStatusHidesItInTheFileOpen(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true,
		Open: "lighthouse/src/lamp.go", HidesStatus: true})
	window := newWindow(test, application)
	window.Frames(2)
	if slices.Contains(window.Texts(), "Modified") {
		test.Error("with the status hidden the file's title still says it was modified")
	}
	if marks := colouredRectangles(window.DrawList(), application.appearance.Look().Modified); marks > 0 {
		test.Errorf("with the status hidden %d marks of changed lines are painted", marks)
	}
	application.sidebar.HidesStatus = false
	window.Frames(2)
	if !slices.Contains(window.Texts(), "Modified") || colouredRectangles(window.DrawList(), application.appearance.Look().Modified) == 0 {
		test.Error("shown again, the status is not in the file's title and gutter")
	}
}

// colouredRectangles counts the rectangles of the last frame filled in a colour.
func colouredRectangles(list *draw2d.List, colour draw2d.Color) int {
	count := 0
	for _, command := range list.Commands {
		if command.Kind == draw2d.RectangleKind && command.Fill == colour {
			count++
		}
	}
	return count
}
