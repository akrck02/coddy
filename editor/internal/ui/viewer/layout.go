package viewer

import "github.com/akrck02/coddy/editor/internal/project/diff"

// layOut works out the mode's presentation, rows and scroll marks, so painting only reads them.
func (view *Viewer) layOut() {
	view.rows, view.diff, view.Hunks, view.Inline, view.Marks = nil, nil, nil, nil, nil
	view.scrollMarks = barMarks{}
	view.shown = view.presentationFor()
	defer func() { view.List.Count = view.RowCount() }()
	if view.Document == nil {
		return
	}
	view.shown.layOut(view)
	view.scrollMarks = view.shown.barMarks(view)
}

// countChanges counts the lines added and gone, and marks the lines of the file that changed.
func (view *Viewer) countChanges() {
	document := view.Document
	if document.Changed {
		view.Added, view.Gone = diff.Counts(document.Diff)
		view.Marks = diff.LineMarks(document.Diff)
	}
}

// showsRows tells whether the view shows rows, folds among them, rather than the file's lines.
func (view *Viewer) showsRows() bool { return view.shown.showsRows() }
