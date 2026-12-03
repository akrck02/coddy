package viewer

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/document"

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
	view.layout.rows, view.layout.diff = diff.FocusRows(len(linesOf(view.Document)), focus, view.folds.context(view.Mode), view.folds.opened)
	view.Hunks = diff.FocusStarts(view.layout.rows, focus)
	view.layout.useColumns = columnsOfUses(view.Document, linesOf(view.Document), view.Uses)
}

// columnsOfUses turns the uses, in characters of a document's lines as read, into screen columns: a tab
// takes up to highlight's tab width in columns, which the coloured lines, their tabs turned into spaces, no longer tell.
func columnsOfUses(document *document.Document, lines []highlight.Line, uses map[int][]diff.Span) map[int][]diff.Span {
	read := strings.Split(document.Text, "\n")
	columns := make(map[int][]diff.Span, len(uses))
	for number, spans := range uses {
		text := lineAt(lines, number).Text() // a file not read as text has only its coloured lines
		if document.Text != "" && number >= 1 && number <= len(read) {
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

// paintRow paints a line of the uses view, washed when it uses the name, more behind each use.
func (usesPresentation) paintRow(view *Viewer, painter painting, index int, top, baseline float32) {
	look, area, drawing := painter.look, painter.area, painter.drawing
	number := view.layout.rows[index].Line.NewNumber
	numberInk := look.LineNumber
	if spans := view.layout.useColumns[number]; len(spans) > 0 {
		drawing.Rectangle(painter.rowArea(top), 0, look.Theme.PrimaryTint, draw2d.Color{}, 0)
		drawing.Rectangle(draw2d.Rectangle{X: area.X, Y: top, Width: gutterMarkWidth, Height: painter.list.RowHeight}, 0, look.Theme.Primary, draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
		drawing.PushClip(painter.codeArea)
		for _, span := range spans {
			drawing.Rectangle(painter.columnsArea(span.Start, span.End, top, 2), 3, look.Theme.Selection, draw2d.Color{}, 0)
		}
		drawing.PopClip()
	}
	if number == view.MarkedLine && view.MarkedLine > 0 {
		drawing.Rectangle(painter.rowArea(top), 0, look.Hover.WithAlpha(0.8), draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
	}
	painter.number(number, area.X, painter.numberWidth, baseline, numberInk)
	painter.code(lineAt(linesOf(view.Document), number), baseline)
}

// barMarks marks each run of lines that use the name.
func (usesPresentation) barMarks(view *Viewer) barMarks {
	marks := barMarks{rows: len(view.layout.rows)}
	for index, row := range view.layout.rows {
		if !row.IsFold() && len(view.Uses[row.Line.NewNumber]) > 0 {
			marks.add(index, useBarMark)
		}
	}
	return marks
}

// marksAreGits is false: the uses' marks are not git's, so they show whatever git's status shows.
func (usesPresentation) marksAreGits() bool { return false }

func (usesPresentation) foldedLines() string { return "lines without uses" }
