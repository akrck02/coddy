package viewer

import (
	"github.com/akrck02/coddy/editor/internal/project/document"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/draw2d"
)

// changesPresentation shows a changed file as its diff, folding unchanged lines far from a change.
type changesPresentation struct{}

// layOut lays the diff out in rows and finds its runs of changes and the words changed in them.
func (changesPresentation) layOut(view *Viewer) {
	view.Added, view.Gone, view.Marks = countChanges(view.Document)
	document := view.Document
	view.layout.rows, view.layout.diff = diff.Rows(document.Diff, view.folds.context(view.Mode), view.folds.opened), document.Diff
	view.Hunks = diff.HunkStarts(view.layout.rows)
	view.Inline = diff.InlineChanges(view.layout.rows, func(line versioncontrol.DiffLine) []rune {
		if line.Kind == versioncontrol.Removal {
			return []rune(lineAt(document.OldLines, line.OldNumber).Text())
		}
		return []rune(lineAt(document.NewLines, line.NewNumber).Text())
	})
}

func (changesPresentation) showsRows() bool { return true }

// gutterWidth holds two numbers, the old and the new, and the sign of the change.
func (changesPresentation) gutterWidth(view *Viewer, numberWidth float32) float32 {
	return numberWidth*2 + view.font.charWidth*2 + changesGutterRoom
}

// changesGutterRoom is the room after the sign of a change, in pixels.
const changesGutterRoom float32 = 6

// paintRow paints a line of the diff: its wash, its two numbers, its sign and its code.
func (changesPresentation) paintRow(view *Viewer, painter painting, index int, top, baseline float32) {
	look, area, drawing := painter.look, painter.area, painter.drawing
	line := view.layout.rows[index].Line
	style := styleOf(view.Document, line, look)
	if style.lineWash.IsVisible() {
		painter.wash(style, view.Inline[index], top)
	}
	numberInk := look.LineNumber
	if line.Kind != versioncontrol.Removal && line.NewNumber == view.MarkedLine && view.MarkedLine > 0 {
		drawing.Rectangle(painter.rowArea(top), 0, look.Hover.WithAlpha(0.8), draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
	}
	if line.Kind != versioncontrol.Context {
		numberInk = style.signColour.WithAlpha(0.75)
	}
	painter.number(line.OldNumber, area.X, painter.numberWidth, baseline, numberInk)
	painter.number(line.NewNumber, area.X+painter.numberWidth, painter.numberWidth, baseline, numberInk)
	if style.sign != "" {
		drawing.Text(style.sign, area.X+painter.numberWidth*2+painter.font.charWidth/2, baseline, painter.font.size, draw2d.Mono, style.signColour)
	}
	painter.code(style.code, baseline)
	if line.Kind != versioncontrol.Removal {
		painter.comment(view.Comments[line.NewNumber], style.code.Columns, area.X+painter.gutter-20, baseline)
	}
}

// barMarks marks each run of lines added (green) or removed (red).
func (changesPresentation) barMarks(view *Viewer) barMarks {
	marks := barMarks{rows: len(view.layout.rows)}
	for index, row := range view.layout.rows {
		switch {
		case row.IsFold() || row.Line.Kind == versioncontrol.Context:
		case row.Line.Kind == versioncontrol.Removal:
			marks.add(index, deletedBarMark)
		default:
			marks.add(index, createdBarMark)
		}
	}
	return marks
}

func (changesPresentation) marksAreGits() bool { return true }

func (changesPresentation) foldedLines() string { return "unchanged lines" }

// lineStyle is how a line of the diff is drawn: its code, its sign and the colours of a change.
type lineStyle struct {
	code       highlight.Line
	sign       string
	signColour draw2d.Color
	lineWash   draw2d.Color
	wordWash   draw2d.Color
	edge       draw2d.Color
}

// styleOf picks a diff line's code from the side of the document it is on, and its colours from how it changed.
func styleOf(document *document.Document, line versioncontrol.DiffLine, look theme.Look) lineStyle {
	switch line.Kind {
	case versioncontrol.Insertion:
		return lineStyle{code: lineAt(document.NewLines, line.NewNumber), sign: "+", signColour: look.Created,
			lineWash: look.CreatedLine, wordWash: look.CreatedWord, edge: look.Created}
	case versioncontrol.Removal:
		return lineStyle{code: lineAt(document.OldLines, line.OldNumber), sign: "−", signColour: look.Deleted,
			lineWash: look.DeletedLine, wordWash: look.DeletedWord, edge: look.Deleted}
	}
	return lineStyle{code: lineAt(document.NewLines, line.NewNumber)} // an unchanged line has no sign
}

// wash paints a changed line's background and edge, stronger behind the words changed.
func (painter painting) wash(style lineStyle, changed diff.Span, top float32) {
	drawing, rowArea := painter.drawing, painter.rowArea(top)
	drawing.Rectangle(rowArea, 0, style.lineWash, draw2d.Color{}, 0)
	drawing.Rectangle(draw2d.Rectangle{X: rowArea.X, Y: top, Width: gutterMarkWidth, Height: rowArea.Height}, 0, style.edge, draw2d.Color{}, 0)
	if changed.End <= changed.Start {
		return
	}
	drawing.PushClip(painter.codeArea)
	drawing.Rectangle(painter.columnsArea(changed.Start, changed.End, top, 2), 3, style.wordWash, draw2d.Color{}, 0)
	drawing.PopClip()
}

// folds are how the view folds unchanged lines: the modes that show every one, and the folds
// opened by hand.
type folds struct {
	unfolded map[Mode]bool
	opened   map[int]bool // by where they start in the diff
}

// context is how many unchanged lines a mode keeps around a change: -1 for every one.
func (folded *folds) context(mode Mode) int {
	if folded.unfolded[mode] {
		return -1
	}
	return foldContext
}

// Unfolded tells whether the view shows every unchanged line.
func (view *Viewer) Unfolded() bool { return view.folds.unfolded[view.Mode] }

// ToggleContext shows every unchanged line, or folds them again.
func (view *Viewer) ToggleContext() {
	view.folds.unfolded[view.Mode] = !view.folds.unfolded[view.Mode]
	view.layOut()
	view.List.Clamp()
}

// OpenFoldInSight opens the first fold that can be seen.
func (view *Viewer) OpenFoldInSight() {
	first, last := view.List.Visible()
	for index := first; index < last && index < len(view.layout.rows); index++ {
		if view.layout.rows[index].IsFold() {
			view.folds.opened[view.layout.rows[index].FoldStart] = true
			view.layOut()
			return
		}
	}
}
