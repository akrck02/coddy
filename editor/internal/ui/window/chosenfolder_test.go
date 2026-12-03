package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/chosenfolder"
	"slices"
	"testing"

	"github.com/akrck02/go-renderer/input"
)

func TestTheBreadcrumbsFoldersAreNotButtons(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true})
	window := newWindow(test, application)
	application.openByLabel("lighthouse/src/lamp.go")
	window.Frames(2)
	if !slices.Contains(window.Texts(), "src") {
		test.Fatalf("the breadcrumb does not name the folder src: %v", window.Texts())
	}
	if err := window.Click("src"); err == nil {
		test.Error("the crumb src can be clicked")
	}
}

func TestAFolderChosenInTheSidebarAsksToChooseOneOfItsFiles(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true})
	window := newWindow(test, application)
	application.openByLabel("lighthouse/src/lamp.go")
	window.Frames(2)
	selectRow(test, application, "src")
	press(window, input.KeyEnter)
	window.Frames(2)
	if !application.folder.Shown || application.folder.Path != "src" {
		test.Errorf("choosing the folder src shows %q (shown %v)", application.folder.Path, application.folder.Shown)
	}
	if !slices.Contains(window.Texts(), chosenfolder.Hint) || application.folder.Crumbs()[len(application.folder.Crumbs())-1] != "src" {
		test.Errorf("the folder src does not ask to choose a file: %v", window.Texts())
	}
	selectRow(test, application, "lighthouse")
	press(window, input.KeyDown)
	press(window, input.KeyUp)
	window.Frames(2)
	if crumbs := application.folder.Crumbs(); len(crumbs) != 1 || crumbs[0] != "lighthouse" {
		test.Errorf("moving onto the project does not name it: %v", window.Texts())
	}
	application.openByLabel("lighthouse/src/lamp.go")
	if application.folder.Shown {
		test.Error("opening a file leaves the folder in its place")
	}
}
