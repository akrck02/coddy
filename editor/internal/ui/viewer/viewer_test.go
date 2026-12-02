package viewer

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/ui/pane"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

func lines(count int) []highlight.Line {
	result := make([]highlight.Line, count)
	for index := range result {
		result[index] = highlight.Line{Spans: []highlight.Span{{Text: "beam"}}, Columns: 4}
	}
	return result
}

func TestAnUnchangedFileIsOnlyShownWhole(test *testing.T) {
	view := New(pane.Models{})
	file := workspace.FileReference{Project: 0, Path: "lighthouse/lamp.txt"}
	view.Start(file, &project.Project{Name: "lighthouse"})
	view.Show(&document.Document{Path: file.Path, NewLines: lines(4)}, true)
	view.SetMode(DiffView)
	if view.Mode != FileView || view.RowCount() != 4 {
		test.Errorf("an unchanged file shows in mode %d with %d rows, want the whole file of 4 lines", view.Mode, view.RowCount())
	}
}

func TestAChangedFileOpensOnItsChangesWhenAsked(test *testing.T) {
	view := New(pane.Models{})
	file := workspace.FileReference{Project: 0, Path: "lighthouse/lamp.txt"}
	view.Start(file, &project.Project{Name: "lighthouse"})
	view.Show(&document.Document{
		Path: file.Path, Changed: true, Change: versioncontrol.Change{Path: file.Path, Status: versioncontrol.Modified},
		OldLines: lines(1), NewLines: lines(1),
		Diff: []versioncontrol.DiffLine{{Kind: versioncontrol.Removal, OldNumber: 1}, {Kind: versioncontrol.Insertion, NewNumber: 1}},
	}, true)
	if view.Mode != DiffView || view.Added != 1 || view.Gone != 1 {
		test.Errorf("a changed file shows in mode %d with +%d −%d, want its diff with +1 −1", view.Mode, view.Added, view.Gone)
	}
}

// A use is found in characters of the file as read, and drawn over a line whose tabs became
// spaces: its mark must start where the name is drawn, past the tab's whole stop.
func TestAUseAfterATabIsMarkedWhereTheNameIsDrawn(test *testing.T) {
	view := New(pane.Models{})
	file := workspace.FileReference{Project: 0, Path: "lighthouse/lamp.go"}
	text := "package lamp\n\nfunc Lamp() int {\n\treturn Beam()\n}\n"
	view.Start(file, &project.Project{Name: "lighthouse"})
	view.Uses = map[int][]diff.Span{4: {{Start: 8, End: 12}}} // "Beam", after a tab and "return "
	view.Show(&document.Document{Path: file.Path, Editable: true, Text: text, NewLines: highlight.Lines(file.Path, text)}, false)
	drawn := view.layout.useColumns[4]
	if view.Mode != UsesView || len(drawn) != 1 || drawn[0] != (diff.Span{Start: 11, End: 15}) {
		test.Errorf("in mode %d the use is marked at %+v, want columns 11 to 15, where Beam is drawn", view.Mode, drawn)
	}
}

// Servers count a tab as one character, and it is drawn as spaces to its stop: a place is the
// former, and it is found where the latter puts its character.
func TestAPlaceAfterTabsCountsThemAsCharactersAndIsDrawnPastTheirStops(test *testing.T) {
	view := New(pane.Models{})
	file := workspace.FileReference{Project: 0, Path: "lighthouse/lamp.go"}
	text := "package lamp\n\n\t\treturn Beam()\n"
	view.Start(file, &project.Project{Name: "lighthouse"})
	view.Show(&document.Document{Path: file.Path, Editable: true, Text: text, NewLines: highlight.Lines(file.Path, text)}, false)
	view.code.charWidth = 10
	if line := view.LineText(2); line != "\t\treturn Beam()" {
		test.Fatalf("the line is %q, want it with its tabs", line)
	}
	beam := Place{Line: 2, Column: 9} // two tabs, "return", a space
	if x, _ := view.PointOf(beam); x != 155 {
		test.Errorf("Beam's B is pointed at x %v, want 155: column 15, past two tab stops", x)
	}
}
