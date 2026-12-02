package viewer

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/go-renderer/draw2d"
)

// usesPresentation shows the file with a name's uses washed and the lines away from them folded.
type usesPresentation struct{}

// layOut folds the lines away from the uses and finds where each run of uses starts.
func (usesPresentation) layOut(view *Viewer) {
	focus := map[int]bool{}
	for number := range view.Uses {
		focus[number] = true
	}
	view.rows, view.diff = diff.FocusRows(len(view.lines()), focus, view.foldContext(), view.openedFolds)
	view.Hunks = diff.FocusStarts(view.rows, focus)
	view.useColumns = view.columnsOfUses()
}

// columnsOfUses turns the uses, in characters of their lines as read, into screen columns: a tab
// takes up to highlight's tab width in columns, which the coloured lines, their tabs turned into spaces, no longer tell.
func (view *Viewer) columnsOfUses() map[int][]diff.Span {
	read := strings.Split(view.Document.Text, "\n")
	columns := make(map[int][]diff.Span, len(view.Uses))
	for number, spans := range view.Uses {
		text := lineAt(view.lines(), number).Text() // a file not read as text has only its coloured lines
		if view.Document.Text != "" && number >= 1 && number <= len(read) {
			text = strings.TrimSuffix(read[number-1], "\r")
		}
		for _, span := range spans {
			columns[number] = append(columns[number], diff.Span{Start: highlight.Column(text, span.Start), End: highlight.Column(text, span.End)})
		}
	}
	return columns
}

func (usesPresentation) showsRows() bool { return true }

func (usesPresentation) gutterWidth(view *Viewer, numberWidth float32) float32 {
	return numberWidth + wholeFileGutterRoom
}

func (usesPresentation) paintRow(view *Viewer, painter painting, index int, top, baseline float32) {
	view.paintUseLine(painter, index, top, baseline)
}

// barMarks marks each run of lines that use the name.
func (usesPresentation) barMarks(view *Viewer) barMarks {
	marks := barMarks{rows: len(view.rows)}
	for index, row := range view.rows {
		if !row.IsFold() && len(view.Uses[row.Line.NewNumber]) > 0 {
			marks.add(index, useBarMark)
		}
	}
	return marks
}

// marksAreGits is false: the uses' marks are not git's, so they show whatever git's status shows.
func (usesPresentation) marksAreGits() bool { return false }

func (usesPresentation) foldedLines() string { return "lines without uses" }

// paintUseLine paints a line of the uses view, washed when it uses the name, more behind each use.
func (view *Viewer) paintUseLine(painter painting, index int, top, baseline float32) {
	look, area, drawing := painter.look, painter.area, painter.drawing
	number := view.rows[index].Line.NewNumber
	rowArea := draw2d.Rectangle{X: area.X, Y: top, Width: area.Width, Height: view.List.RowHeight}
	numberInk := look.LineNumber
	if spans := view.useColumns[number]; len(spans) > 0 {
		drawing.Rectangle(rowArea, 0, look.Theme.PrimaryTint, draw2d.Color{}, 0)
		drawing.Rectangle(draw2d.Rectangle{X: area.X, Y: top, Width: gutterMarkWidth, Height: view.List.RowHeight}, 0, look.Theme.Primary, draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
		drawing.PushClip(painter.codeArea)
		for _, span := range spans {
			x := painter.codeArea.X + float32(span.Start)*view.font.charWidth - view.List.OffsetX
			word := draw2d.Rectangle{X: x, Y: top + 2, Width: float32(span.End-span.Start) * view.font.charWidth, Height: view.List.RowHeight - 4}
			drawing.Rectangle(word, 3, look.Theme.Selection, draw2d.Color{}, 0)
		}
		drawing.PopClip()
	}
	if number == view.MarkedLine && view.MarkedLine > 0 {
		drawing.Rectangle(rowArea, 0, look.Hover.WithAlpha(0.8), draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
	}
	view.paintNumber(drawing, number, area.X, painter.numberWidth, baseline, numberInk)
	view.paintCode(drawing, painter.look, lineAt(view.lines(), number), painter.codeArea, baseline)
}
