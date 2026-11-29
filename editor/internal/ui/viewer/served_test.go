package viewer

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

func TestAServerIsToldTheFileOpenOnlyWhenItCanBeEdited(test *testing.T) {
	view := New(pane.Models{})
	if served := view.ServedFile(); served.Project != "" {
		test.Errorf("with no file open the server is told of %+v", served)
	}
	file := workspace.FileReference{Path: "lamp.go"}
	view.Start(file, &project.Project{Name: "lighthouse", Path: "/projects/lighthouse"})
	view.Show(&document.Document{Path: file.Path, NewLines: lines(2)}, true)
	if served := view.ServedFile(); served.Project != "/projects/lighthouse" || served.Path != "" {
		test.Errorf("a file that cannot be edited is told as %+v, want its project alone", served)
	}
	view.Document.Editable = true
	if served := view.ServedFile(); served.Path != "/projects/lighthouse/lamp.go" || served.Document != view.Document {
		test.Errorf("an editable file is told as %+v", served)
	}
}
