// Package pluginmenu is what plugins add to the window's menu: their actions on the file open, the
// file an action made last, and the pull requests of a review source, listed to choose one to
// review. It is given the window's models and plugins, and asks the window only what it alone
// knows, through Window.
package pluginmenu

import (
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
)

// Window is what the menu asks of the window it is in.
type Window interface {
	// ShownProject is the project shown: the one of the file open, or of the row selected; nil for none.
	ShownProject() *project.Project
	// ShowReview reads a project again, now reviewed, and shows its changes and comments.
	ShowReview(path string)
}

// Menu is the plugins' part of the menu, and what it keeps between frames.
type Menu struct {
	models    pane.Models
	window    Window
	viewer    *viewer.Viewer
	installed []*plugins.Plugin
	// made is the file an action made last, which the menu offers to open
	made made
	// reviewing lists the pull requests to choose from
	reviewing reviewing
}

// New is the plugins' part of the menu of a window, acting on the file its viewer has open, for
// the plugins installed.
func New(models pane.Models, window Window, view *viewer.Viewer, installed []*plugins.Plugin) Menu {
	return Menu{models: models, window: window, viewer: view, installed: installed}
}

// fileOpen is the path on disk of the file open, "" when none is.
func (menu *Menu) fileOpen() string {
	if !menu.viewer.IsOpen() || menu.viewer.Project == nil {
		return ""
	}
	return menu.viewer.Path()
}

// BuildItems are the menu's items of the plugins ready: each action, while a file is open, the
// file an action made last, to open, and each review source's pull requests.
func (menu *Menu) BuildItems(context *ui.Context) {
	menu.buildActionItems(context)
	menu.buildReviewItems(context)
}
