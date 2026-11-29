package viewer

import (
	"fmt"
	"github.com/akrck02/coddy/editor/internal/project/diff"

	"github.com/akrck02/go-renderer/draw2d"
)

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
