package pane

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
)

func TestARevealAskedBeforeTheListIsPlacedHappensOncePlaced(test *testing.T) {
	list := Scroller{RowHeight: 10, Count: 100}
	list.Reveal(50)
	if list.Offset != 0 {
		test.Fatalf("an unplaced list scrolled to %v", list.Offset)
	}
	list.Place(draw2d.Rectangle{Width: 200, Height: 100})
	first, last := list.Visible()
	if 50 < first || 50 >= last {
		test.Errorf("row 50 is not in sight once placed: rows %d to %d are", first, last)
	}
}

func TestTheScrollStaysInsideTheContent(test *testing.T) {
	list := Scroller{RowHeight: 10, Count: 5}
	list.Place(draw2d.Rectangle{Width: 200, Height: 100})
	list.Offset = 400
	list.Clamp()
	if list.Offset != 0 {
		test.Errorf("a list shorter than its view scrolled to %v", list.Offset)
	}
}

func TestAMarginKeepsRoomAboveTheFirstRowAndBelowTheLast(test *testing.T) {
	list := Scroller{RowHeight: 20, Count: 10, Margin: 8}
	list.Place(draw2d.Rectangle{X: 0, Y: 100, Width: 300, Height: 100})
	if top := list.RowTop(0); top != 108 {
		test.Errorf("the first row starts at %v, want 108, a margin below the top", top)
	}
	if height := list.ContentHeight(); height != 216 {
		test.Errorf("the content is %v tall, want 216: ten rows and two margins", height)
	}
	if row := list.RowAt(10, 104); row != -1 {
		test.Errorf("a point in the top margin is on row %d", row)
	}
	if row := list.RowAt(10, 109); row != 0 {
		test.Errorf("a point just below the margin is on row %d, want 0", row)
	}
	list.Offset = list.ContentHeight() - list.Area.Height
	if bottom := list.RowTop(9) + list.RowHeight; bottom != list.Area.Bottom()-8 {
		test.Errorf("scrolled to the end, the last row ends at %v, want a margin above %v", bottom, list.Area.Bottom())
	}
	if first, last := list.Visible(); first != 5 || last != 10 {
		test.Errorf("scrolled to the end, rows %d to %d are in sight, want 5 to 10", first, last)
	}
}

func TestAChosenRowStaysAmongTheRows(test *testing.T) {
	cases := []struct{ index, count, wanted int }{{-3, 5, 0}, {2, 5, 2}, {9, 5, 4}, {4, 0, 0}}
	for _, each := range cases {
		if got := Within(each.index, each.count); got != each.wanted {
			test.Errorf("row %d of %d is kept as %d, not %d", each.index, each.count, got, each.wanted)
		}
	}
}

func TestTheKeyboardGoesToTheViewerOnlyWhileAFileIsOpen(test *testing.T) {
	var keyboard Keyboard
	keyboard.Toggle(false)
	if keyboard.Focus != SidebarFocus {
		test.Fatal("the keyboard left the sidebar with no file open")
	}
	keyboard.Toggle(true)
	if keyboard.Focus != ViewerFocus {
		test.Fatal("the keyboard did not go to the file open")
	}
	keyboard.Toggle(true)
	if keyboard.Focus != SidebarFocus {
		test.Error("the keyboard did not come back to the sidebar")
	}
}

func TestOnlyTheFileShownIsOpenedOrUnsaved(test *testing.T) {
	shown := workspace.FileReference{Path: "lamp.go"}
	other := workspace.FileReference{Path: "tower.go"}
	opened := Opened{Shown: func() (workspace.FileReference, bool) { return shown, true }, Unsaved: func() bool { return true }}
	if !opened.Is(shown) || !opened.HasUnsaved(shown) {
		test.Error("the file shown, edited, is not opened and unsaved")
	}
	if opened.Is(other) || opened.HasUnsaved(other) {
		test.Error("another file is opened or unsaved")
	}
	closed := Opened{Shown: func() (workspace.FileReference, bool) { return shown, false }, Unsaved: func() bool { return true }}
	if closed.Is(shown) {
		test.Error("a file is opened while the viewer shows none")
	}
}

// twentyRows is a list of 20 rows of 10 pixels, placed to show ten of them.
func twentyRows() Scroller {
	list := Scroller{RowHeight: 10, Count: 20}
	list.Place(draw2d.Rectangle{Width: 200, Height: 100})
	return list
}

func TestAPageDownKeepsTheLastTwoRowsInSight(test *testing.T) {
	list := twentyRows()
	list.ScrollPages(1)
	if list.Offset != 80 {
		test.Errorf("a page down scrolled %v pixels, want 80: ten rows less the two read on from", list.Offset)
	}
}

func TestARowAlreadyAtTheMarkerIsNotSteppedToAgain(test *testing.T) {
	list := twentyRows()
	list.Offset = 60 // the marker, a third down, is on row 9
	list.StepTo([]int{9}, 1)
	if list.Offset != 60 {
		test.Errorf("stepping on from the only row at the marker moved the list to %v, want it left at 60", list.Offset)
	}
}
