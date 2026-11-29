package viewer

import (
	"fmt"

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
	view.countChanges()
	document := view.Document
	view.rows, view.diff = diff.Rows(document.Diff, view.foldContext(), view.openedFolds), document.Diff
	view.Hunks = diff.HunkStarts(view.rows)
	view.Inline = diff.InlineChanges(view.rows, func(line versioncontrol.DiffLine) []rune {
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

func (changesPresentation) paintRow(view *Viewer, painter painting, index int, top, baseline float32) {
	view.paintDiffLine(painter, index, top, baseline)
}

// barMarks marks each run of lines added (green) or removed (red).
func (changesPresentation) barMarks(view *Viewer) barMarks {
	marks := barMarks{rows: len(view.rows)}
	for index, row := range view.rows {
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

// styleOf picks a diff line's code from the side it is on, and its colours from how it changed.
func (view *Viewer) styleOf(line versioncontrol.DiffLine, look theme.Look) lineStyle {
	document := view.Document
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

// paintDiffLine paints a line of the diff: its wash, its two numbers, its sign and its code.
func (view *Viewer) paintDiffLine(painter painting, index int, top, baseline float32) {
	look, area, drawing := painter.look, painter.area, painter.drawing
	line := view.rows[index].Line
	style := view.styleOf(line, look)
	rowArea := draw2d.Rectangle{X: area.X, Y: top, Width: area.Width, Height: view.List.RowHeight}
	if style.lineWash.IsVisible() {
		view.paintWash(painter, index, style, rowArea)
	}
	numberInk := look.LineNumber
	if line.Kind != versioncontrol.Removal && line.NewNumber == view.MarkedLine && view.MarkedLine > 0 {
		drawing.Rectangle(rowArea, 0, look.Hover.WithAlpha(0.8), draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
	}
	if line.Kind != versioncontrol.Context {
		numberInk = style.signColour.WithAlpha(0.75)
	}
	view.paintNumber(drawing, line.OldNumber, area.X, painter.numberWidth, baseline, numberInk)
	view.paintNumber(drawing, line.NewNumber, area.X+painter.numberWidth, painter.numberWidth, baseline, numberInk)
	if style.sign != "" {
		drawing.Text(style.sign, area.X+painter.numberWidth*2+view.font.charWidth/2, baseline, view.font.size, draw2d.Mono, style.signColour)
	}
	view.paintCode(drawing, painter.look, style.code, painter.codeArea, baseline)
	if line.Kind != versioncontrol.Removal {
		view.paintComment(painter, line.NewNumber, style.code.Columns, area.X+painter.gutter-20, baseline)
	}
}

// paintWash paints a changed line's background and edge, stronger behind the changed words.
func (view *Viewer) paintWash(painter painting, index int, style lineStyle, rowArea draw2d.Rectangle) {
	drawing, top := painter.drawing, rowArea.Y
	drawing.Rectangle(rowArea, 0, style.lineWash, draw2d.Color{}, 0)
	drawing.Rectangle(draw2d.Rectangle{X: rowArea.X, Y: top, Width: gutterMarkWidth, Height: view.List.RowHeight}, 0, style.edge, draw2d.Color{}, 0)
	span, found := view.Inline[index]
	if !found || span.End <= span.Start {
		return
	}
	x := painter.codeArea.X + float32(span.Start)*view.font.charWidth - view.List.OffsetX
	word := draw2d.Rectangle{X: x, Y: top + 2, Width: float32(span.End-span.Start) * view.font.charWidth, Height: view.List.RowHeight - 4}
	drawing.PushClip(painter.codeArea)
	drawing.Rectangle(word, 3, style.wordWash, draw2d.Color{}, 0)
	drawing.PopClip()
}

// paintFold paints the row that stands for lines folded away.
func (view *Viewer) paintFold(painter painting, row diff.Row, top, baseline float32) {
	palette, area := painter.context.Theme, painter.area
	rowArea := draw2d.Rectangle{X: area.X, Y: top, Width: area.Width, Height: view.List.RowHeight}
	painter.drawing.Rectangle(rowArea, 0, painter.look.Hover.WithAlpha(0.6), draw2d.Color{}, 0)
	painter.drawing.Icon("unfold-vertical", area.X+painter.gutter-20, top+(view.List.RowHeight-12)/2, 12, palette.InkQuiet)
	label := view.foldWordsOf(foldLabel{row.Folded, view.shown.foldedLines()})
	painter.drawing.Text(label, painter.codeArea.X, baseline, palette.SmallTextSize, draw2d.Regular, palette.InkQuiet)
}

// foldLabel is what a fold's words say: how many lines it holds, and what lines they are.
type foldLabel struct {
	lines int
	what  string
}

// foldWordsOf are a fold's words, made the first time a fold of that size shows.
func (view *Viewer) foldWordsOf(label foldLabel) string {
	if words, made := view.foldWords[label]; made {
		return words
	}
	if view.foldWords == nil {
		view.foldWords = map[foldLabel]string{}
	}
	words := fmt.Sprintf("%d %s", label.lines, label.what)
	view.foldWords[label] = words
	return words
}

// foldContext is how many unchanged lines the view keeps around a change: -1 for every one.
func (view *Viewer) foldContext() int {
	if view.unfolded[view.Mode] {
		return -1
	}
	return foldContext
}

// Unfolded tells whether the view shows every unchanged line.
func (view *Viewer) Unfolded() bool { return view.unfolded[view.Mode] }

// ToggleContext shows every unchanged line, or folds them again.
func (view *Viewer) ToggleContext() {
	view.unfolded[view.Mode] = !view.unfolded[view.Mode]
	view.layOut()
	view.List.Clamp()
}

// OpenFoldInSight opens the first fold that can be seen.
func (view *Viewer) OpenFoldInSight() {
	first, last := view.List.Visible()
	for index := first; index < last && index < len(view.rows); index++ {
		if view.rows[index].IsFold() {
			view.openFold(index)
			return
		}
	}
}

func (view *Viewer) openFold(index int) {
	view.openedFolds[view.rows[index].FoldStart] = true
	view.layOut()
}
