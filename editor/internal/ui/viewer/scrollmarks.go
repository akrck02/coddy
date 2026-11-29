package viewer

import (
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
)

// barMarkKind is what a mark along the scroll bar stands for, which gives its colour.
type barMarkKind int

const (
	createdBarMark barMarkKind = iota
	modifiedBarMark
	deletedBarMark
	useBarMark
)

// barMark is a run of rows marked the same along the scroll bar.
type barMark struct {
	first, count int
	kind         barMarkKind
}

// barMarks marks each run of lines added, changed or with lines removed beside them.
func (wholeFilePresentation) barMarks(view *Viewer) barMarks {
	count := len(view.lines())
	marks := barMarks{rows: count}
	for number := 1; number <= count; number++ {
		switch view.Marks[number] {
		case diff.NoMark:
		case diff.AddedMark:
			marks.add(number-1, createdBarMark)
		case diff.ModifiedMark:
			marks.add(number-1, modifiedBarMark)
		default:
			marks.add(number-1, deletedBarMark)
		}
	}
	return marks
}

// add marks a row, joining it to the run before it when they touch and are of the same kind.
func (marks *barMarks) add(row int, kind barMarkKind) {
	if last := len(marks.runs) - 1; last >= 0 {
		run := &marks.runs[last]
		if run.kind == kind && run.first+run.count == row {
			run.count++
			return
		}
	}
	marks.runs = append(marks.runs, barMark{first: row, count: 1, kind: kind})
}

func colourOf(kind barMarkKind, look theme.Look) draw2d.Color {
	switch kind {
	case createdBarMark:
		return look.Created
	case modifiedBarMark:
		return look.Modified
	case deletedBarMark:
		return look.Deleted
	}
	return look.Theme.Primary
}

// A scroll bar's mark, in pixels: its width, and its least height, so a single line still shows.
const (
	scrollMarkWidth  float32 = 3
	scrollMarkHeight float32 = 2
)

// paintScrollMarks marks the changes or uses along the scroll bar, one mark per laid-out run.
func (view *Viewer) paintScrollMarks(drawing *draw2d.List, look theme.Look) {
	marks := view.scrollMarks
	if marks.rows == 0 {
		return
	}
	bar := view.List.BarArea()
	rowHeight := bar.Height / float32(marks.rows)
	for _, run := range marks.runs {
		y := bar.Y + float32(run.first)*rowHeight
		height := float32(run.count-1)*rowHeight + max(rowHeight, scrollMarkHeight)
		area := draw2d.Rectangle{X: bar.X - scrollMarkWidth, Y: y, Width: scrollMarkWidth, Height: height}
		drawing.Rectangle(area, 0, colourOf(run.kind, look), draw2d.Color{}, 0)
	}
}
