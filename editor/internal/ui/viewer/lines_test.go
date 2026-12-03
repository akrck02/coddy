package viewer

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// rowHeight is the height of a row in these tests, in pixels: a view of 100 shows ten rows.
const rowHeight = 10

func TestTheLineToComeBackToIsTheOneMarkedWhenNotEditing(test *testing.T) {
	view := presenting(false, nil)
	view.List.RowHeight = rowHeight
	view.RevealLine(changedLine)
	if line := view.LineInSight(); line != changedLine {
		test.Errorf("the line to come back to is %d, want %d, the one marked", line, changedLine)
	}
}

func TestAClickInAFileClosedIsNoPlaceToAskAbout(test *testing.T) {
	view := presenting(false, nil)
	view.clicked, view.clickedSome = Place{Line: 2, Column: 1}, true
	if _, found := view.PlaceAsked(); !found {
		test.Fatal("the place clicked in the file open is not asked about")
	}
	view.Close()
	if place, found := view.PlaceAsked(); found {
		test.Errorf("with the file closed, %+v is still asked about", place)
	}
}

func TestOneStepSidewaysScrollsFourCharacters(test *testing.T) {
	view := presenting(false, nil)
	view.List.RowHeight = rowHeight
	view.font.charWidth = 10
	view.List.ContentWidth = 1000
	view.ScrollSideways(1)
	if view.List.OffsetX != 40 {
		test.Errorf("a step sideways scrolled %v pixels, want 40: four characters of 10", view.List.OffsetX)
	}
}

func TestAColumnAskedForIsUsedByOneJumpOnly(test *testing.T) {
	view := New(pane.Models{})
	file := workspace.FileReference{Path: "lighthouse/lamp.go"}
	text := "package lamp\n\nconst Beam = 12\nconst Keeper = 3\n"
	view.Start(file, &project.Project{Name: "lighthouse"})
	view.Show(&document.Document{Path: file.Path, Editable: true, Text: text, NewLines: highlight.Lines(file.Path, text)}, false)
	view.GoToColumn = 6
	view.RevealLine(3)
	view.RevealLine(4)
	if caret, _ := view.Caret(); caret != (Place{Line: 3, Column: 0}) {
		test.Errorf("the second jump put the caret at %+v, want line 4's start: the column was for the first", caret)
	}
}
