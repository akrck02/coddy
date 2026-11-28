package window

import (
	"testing"

	"github.com/akrck02/go-renderer/input"
)

// The pointer says what a click does: the hand over a row of the sidebar, which a click opens,
// and the text cursor over the code, where a click places the caret.
func TestThePointerShowsWhatAClickDoes(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go", ReadOnly: true})
	window := newWindow(test, application)
	window.Frames(2)
	code := application.viewer.List.Area
	window.MoveTo(code.X+code.Width/2, code.Y+code.Height/4)
	if shape := window.State().CursorShape(); shape != input.CursorText {
		test.Errorf("over the code the pointer is %v, not the text cursor", shape)
	}
	row := application.sidebar.RowArea(0)
	window.MoveTo(row.X+row.Width/2, row.Y+row.Height/2)
	if shape := window.State().CursorShape(); shape != input.CursorHand {
		test.Errorf("over a row of the sidebar the pointer is %v, not the hand", shape)
	}
}
