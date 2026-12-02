package viewer

import (
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/draw2d"
)

// presentation is one way to show a file, chosen when the mode or file changes, not while painting.
type presentation interface {
	// layOut works out the rows to show and the runs (Hunks) the next and previous change step to.
	layOut(view *Viewer)
	// showsRows tells whether it shows rows of a diff, folds among them, rather than the file's lines.
	showsRows() bool
	// gutterWidth is how wide the gutter is beside the code, for numbers numberWidth wide.
	gutterWidth(view *Viewer, numberWidth float32) float32
	// paintRow paints a row that is not a fold: its number, its marks and its code.
	paintRow(view *Viewer, painter painting, index int, top, baseline float32)
	// barMarks are the marks along the scroll bar, a map of where the changes or the uses are.
	barMarks(view *Viewer) barMarks
	// marksAreGits tells whether those marks are git's, shown only while git's status is.
	marksAreGits() bool
	// foldedLines names the lines a fold holds, as its words say: "unchanged lines".
	foldedLines() string
}

// The view's presentations; each is a value without fields, so choosing one costs nothing.
var (
	wholeFile presentation = wholeFilePresentation{}
	changes   presentation = changesPresentation{}
	uses      presentation = usesPresentation{}
)

// presentationFor is the presentation of a mode: the changes only for a document that changed.
func presentationFor(mode Mode, shown *document.Document) presentation {
	switch {
	case mode == UsesView:
		return uses
	case mode == DiffView && shown != nil && shown.Changed:
		return changes
	}
	return wholeFile
}

// wholeFilePresentation shows the file as it is now, marking in the gutter the lines that changed.
type wholeFilePresentation struct{}

// layOut finds where each run of marked lines starts, for the next and previous change to step to.
func (wholeFilePresentation) layOut(view *Viewer) {
	view.Added, view.Gone, view.Marks = countChanges(view.Document)
	for number := 1; number <= len(linesOf(view.Document)); number++ {
		if view.Marks[number] != diff.NoMark && view.Marks[number-1] == diff.NoMark {
			view.Hunks = append(view.Hunks, number-1)
		}
	}
}

func (wholeFilePresentation) showsRows() bool { return false }

func (wholeFilePresentation) gutterWidth(view *Viewer, numberWidth float32) float32 {
	return numberWidth + wholeFileGutterRoom
}

// wholeFileGutterRoom is the room after the line numbers, in pixels, for the marks of a change.
const wholeFileGutterRoom float32 = 14

// paintRow paints a line of the whole file: its number, its mark, its code and the caret.
func (wholeFilePresentation) paintRow(view *Viewer, painter painting, index int, top, baseline float32) {
	look, area := painter.look, painter.area
	number := index + 1
	editing := view.Editing.Buffer != nil && view.models.Keyboard.Types(view.Editable())
	numberInk := look.LineNumber
	if number == view.MarkedLine || (editing && index == view.Editing.Buffer.Caret().Line) {
		painter.drawing.Rectangle(painter.rowArea(top), 0, look.Hover, draw2d.Color{}, 0)
		numberInk = look.ActiveLineNumber
	}
	painter.number(number, area.X, painter.numberWidth, baseline, numberInk)
	if view.ShowsStatus() {
		painter.mark(view.Marks[number], area.X+painter.numberWidth+4, top)
	}
	if view.Editing.Buffer != nil {
		painter.selection(view.Editing.Buffer, index, top)
	}
	line := view.fileLine(index)
	painter.code(line, baseline)
	painter.comment(view.Comments[number], line.Columns, area.X+painter.gutter-20, baseline)
	if editing {
		painter.caret(view.Editing.Buffer, index, top)
	}
}

func (wholeFilePresentation) marksAreGits() bool { return true }

func (wholeFilePresentation) foldedLines() string { return "unchanged lines" }

// barMarks are the runs of marked rows along the scroll bar, so a frame paints one mark per run.
type barMarks struct {
	rows int
	runs []barMark
}

// layout is the file as its mode shows it, worked out when the mode or the file changes so painting
// only reads it: the presentation, the rows of a diff with the diff they show, the uses in screen
// columns (tabs counted to their stop) and the marks along the scroll bar.
type layout struct {
	shown       presentation
	rows        []diff.Row
	diff        []versioncontrol.DiffLine // the file's diff, or the file unchanged for its uses
	useColumns  map[int][]diff.Span
	scrollMarks barMarks
}

// lineOfRow is the line of the file a row shows, from 0; -1 when it shows none.
func (laidOut *layout) lineOfRow(index int) int {
	if index < 0 {
		return -1
	}
	if !laidOut.shown.showsRows() {
		return index
	}
	if index >= len(laidOut.rows) || laidOut.rows[index].IsFold() || laidOut.rows[index].Line.Kind == versioncontrol.Removal {
		return -1
	}
	return laidOut.rows[index].Line.NewNumber - 1
}

// isFold tells whether a row stands for lines folded away.
func (laidOut *layout) isFold(index int) bool {
	return laidOut.shown.showsRows() && index >= 0 && index < len(laidOut.rows) && laidOut.rows[index].IsFold()
}

// layOut works out the mode's layout, so painting only reads it.
func (view *Viewer) layOut() {
	view.Hunks, view.Inline, view.Marks = nil, nil, nil
	view.layout = layout{shown: presentationFor(view.Mode, view.Document)}
	defer func() { view.List.Count = view.RowCount() }()
	if view.Document == nil {
		return
	}
	view.layout.shown.layOut(view)
	view.layout.scrollMarks = view.layout.shown.barMarks(view)
}

// countChanges counts the lines a document added and lost, and marks its lines that changed.
func countChanges(document *document.Document) (added, gone int, marks map[int]diff.Mark) {
	if !document.Changed {
		return 0, 0, nil
	}
	added, gone = diff.Counts(document.Diff)
	return added, gone, diff.LineMarks(document.Diff)
}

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
	count := len(linesOf(view.Document))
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

// paint marks the changes or uses along a scroll bar, one mark per laid-out run.
func (marks barMarks) paint(drawing *draw2d.List, look theme.Look, bar draw2d.Rectangle) {
	if marks.rows == 0 {
		return
	}
	rowHeight := bar.Height / float32(marks.rows)
	for _, run := range marks.runs {
		y := bar.Y + float32(run.first)*rowHeight
		height := float32(run.count-1)*rowHeight + max(rowHeight, scrollMarkHeight)
		area := draw2d.Rectangle{X: bar.X - scrollMarkWidth, Y: y, Width: scrollMarkWidth, Height: height}
		drawing.Rectangle(area, 0, colourOf(run.kind, look), draw2d.Color{}, 0)
	}
}
