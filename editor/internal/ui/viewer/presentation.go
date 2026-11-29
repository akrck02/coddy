package viewer

import "github.com/akrck02/coddy/editor/internal/project/diff"

// presentation is one way to show a file, chosen when the mode or file changes, not while painting.
type presentation interface {
	// layOut works out the rows to show and the runs ] and [ step to.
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

// presentationFor is the presentation of the view's mode: the changes only for a file that changed.
func (view *Viewer) presentationFor() presentation {
	switch {
	case view.Mode == UsesView:
		return uses
	case view.Mode == DiffView && view.Document != nil && view.Document.Changed:
		return changes
	}
	return wholeFile
}

// wholeFilePresentation shows the file as it is now, marking in the gutter the lines that changed.
type wholeFilePresentation struct{}

// layOut steps ] and [ from one run of marked lines to the next.
func (wholeFilePresentation) layOut(view *Viewer) {
	view.countChanges()
	for number := 1; number <= len(view.lines()); number++ {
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

func (wholeFilePresentation) paintRow(view *Viewer, painter painting, index int, top, baseline float32) {
	view.paintFileLine(painter, index, top, baseline)
}

func (wholeFilePresentation) marksAreGits() bool { return true }

func (wholeFilePresentation) foldedLines() string { return "unchanged lines" }

// barMarks are the runs of marked rows along the scroll bar, so a frame paints one mark per run.
type barMarks struct {
	rows int
	runs []barMark
}
