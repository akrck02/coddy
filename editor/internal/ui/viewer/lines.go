package viewer

import (
	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// lines are the lines shown in the file view: as it is now, or as it was for a deleted file.
func (view *Viewer) lines() []highlight.Line {
	document := view.Document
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
	if view.showsRows() {
		return len(view.rows)
	}
	return view.fileLineCount()
}

// fileLine is a line of the file view: of the buffer while editing, coloured while unchanged.
func (view *Viewer) fileLine(index int) highlight.Line {
	if view.Edit == nil {
		return view.lines()[index]
	}
	if view.colouredVersion == view.Edit.Version() && index < len(view.coloured) {
		return view.coloured[index]
	}
	plain := highlight.Uncoloured(view.Edit.Line(index))
	if index < len(view.coloured) && view.coloured[index].Text() == plain.Text() {
		return view.coloured[index]
	}
	return plain
}

func (view *Viewer) fileLineCount() int {
	if view.Edit != nil {
		return view.Edit.LineCount()
	}
	return len(view.lines())
}

func lineAt(lines []highlight.Line, number int) highlight.Line {
	if number < 1 || number > len(lines) {
		return highlight.Line{}
	}
	return lines[number-1]
}

// LineText is the text of a line of the file as it is now, edits included.
func (view *Viewer) LineText(index int) string {
	if index < 0 || index >= view.fileLineCount() {
		return ""
	}
	return view.fileLine(index).Text()
}
