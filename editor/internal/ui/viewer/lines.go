package viewer

import (
	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// linesOf are the lines of a document the file view shows: as it is now, or as it was for a deleted file.
func linesOf(document *document.Document) []highlight.Line {
	if document.Changed && document.Change.Status == versioncontrol.Deleted {
		return document.OldLines
	}
	return document.NewLines
}

// RowCount is how many rows the file takes as shown.
func (view *Viewer) RowCount() int {
	if view.Document == nil {
		return 0
	}
	if view.shown.showsRows() {
		return len(view.rows)
	}
	return view.fileLineCount()
}

// fileLine is a line of the file view: of the buffer while editing, coloured while unchanged.
func (view *Viewer) fileLine(index int) highlight.Line {
	if view.Editing.Buffer == nil {
		return linesOf(view.Document)[index]
	}
	return view.Editing.colouredLine(index)
}

func (view *Viewer) fileLineCount() int {
	if view.Editing.Buffer != nil {
		return view.Editing.Buffer.LineCount()
	}
	return len(linesOf(view.Document))
}

func lineAt(lines []highlight.Line, number int) highlight.Line {
	if number < 1 || number > len(lines) {
		return highlight.Line{}
	}
	return lines[number-1]
}

// LineText is a line of the file as it is now, edits included, as it is on disk: a tab is one
// character, as language servers and a Place count it, not the spaces it is drawn as.
func (view *Viewer) LineText(index int) string {
	if index < 0 || index >= view.fileLineCount() {
		return ""
	}
	if view.Editing.Buffer != nil {
		return view.Editing.Buffer.Line(index)
	}
	return view.fileLine(index).Text() // a file not read as text has only its coloured lines
}

// Place is a place in the file open, as it is now: a line and a character of it, from 0, counted
// in the line as LineText gives it.
type Place struct{ Line, Column int }

// placeAt is the place of the file under a point of the code: in the file view any line, in the
// diff any line the file still has (a removed line is not on disk, where servers read).
func (view *Viewer) placeAt(x, y float32) (Place, bool) {
	if !view.showing || view.Document == nil || x < view.codeLeft {
		return Place{}, false
	}
	line := view.fileLineOfRow(view.List.RowAt(x, y))
	if line < 0 || line >= view.fileLineCount() {
		return Place{}, false
	}
	column := (x - view.codeLeft + view.List.OffsetX) / max(view.font.charWidth, 1)
	return Place{Line: line, Column: highlight.CharacterAt(view.LineText(line), column)}, true
}

// fileLineOfRow is the line of the file a row shows, from 0; -1 when it shows none.
func (view *Viewer) fileLineOfRow(index int) int {
	if index < 0 {
		return -1
	}
	if !view.shown.showsRows() {
		return index
	}
	if index >= len(view.rows) || view.rows[index].IsFold() || view.rows[index].Line.Kind == versioncontrol.Removal {
		return -1
	}
	return view.rows[index].Line.NewNumber - 1
}

// Caret is the place of the caret, while the file is being edited.
func (view *Viewer) Caret() (Place, bool) {
	if !view.Editable() {
		return Place{}, false
	}
	caret := view.Editing.Buffer.Caret()
	return Place{Line: caret.Line, Column: caret.Column}, true
}

// PlaceAsked is the place a command about a name asks about: the caret while editing, otherwise
// the place clicked last.
func (view *Viewer) PlaceAsked() (Place, bool) {
	if place, editing := view.Caret(); editing {
		return place, true
	}
	return view.clicked, view.clickedSome && view.showing
}

// LineInSight is the line, from 1, to come back to: the caret's while editing, otherwise the
// marked line, or the first in sight.
func (view *Viewer) LineInSight() int {
	if place, editing := view.Caret(); editing {
		return place.Line + 1
	}
	if view.MarkedLine > 0 {
		return view.MarkedLine
	}
	if view.List.RowHeight <= 0 {
		return 1
	}
	return view.fileLineOfRow(max(view.List.RowOf(view.List.Area.Y), 0)) + 1
}

// PlaceCaret puts the caret at a place of the file being edited, and keeps it in sight.
func (view *Viewer) PlaceCaret(place Place) {
	if view.Editable() {
		view.Editing.Buffer.Place(text.Position(place), false)
		view.revealCaret()
	}
}

// PointOf is the middle of a place where it was drawn last: where tests point and cards go.
func (view *Viewer) PointOf(place Place) (x, y float32) {
	column := highlight.Column(view.LineText(place.Line), place.Column)
	x = view.codeLeft + (float32(column)+0.5)*view.font.charWidth - view.List.OffsetX
	y = view.List.RowTop(place.Line) + view.List.RowHeight/2
	return x, y
}

// RevealLine scrolls to a line of the file as it is now and marks it, opening the fold it is in
// when the diff is shown.
func (view *Viewer) RevealLine(number int) {
	view.GoTo = 0
	view.MarkedLine = number
	if view.Editing.Buffer != nil { // the caret goes there too, at the column asked for
		view.Editing.Buffer.Place(text.Position{Line: number - 1, Column: view.GoToColumn}, false)
	}
	view.GoToColumn = 0
	if !view.shown.showsRows() {
		view.List.RevealNearTop(max(min(number-1, view.RowCount()-1), 0))
		return
	}
	for attempt := 0; attempt < 2; attempt++ {
		for index, row := range view.rows {
			if !row.IsFold() && row.Line.Kind != versioncontrol.Removal && row.Line.NewNumber == number {
				view.List.RevealNearTop(index)
				return
			}
		}
		// the line is folded away: open its fold and look again
		for _, row := range view.rows {
			if !row.IsFold() {
				continue
			}
			for offset := 0; offset < row.Folded; offset++ {
				if line := view.diff[row.FoldStart+offset]; line.NewNumber == number {
					view.folds.opened[row.FoldStart] = true
				}
			}
		}
		view.layOut()
	}
}

// ScrollSideways scrolls by steps of sidewaysCharacters, right for more than 0.
func (view *Viewer) ScrollSideways(steps int) {
	view.List.OffsetX += float32(steps) * view.font.charWidth * sidewaysCharacters
	view.List.Clamp()
}

// sidewaysCharacters are how many characters one press of ← or → scrolls.
const sidewaysCharacters = 4
