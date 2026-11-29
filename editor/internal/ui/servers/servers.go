// Package servers is the window's view of its language servers: the status bar's button, its
// list, and the panel that says what each server does, project by project.
package servers

import (
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
)

// Panel is the servers' button, its list and the panel, and what of them is open.
type Panel struct {
	models pane.Models
	fleet  *fleet.Fleet
	// open shows the panel; listed shows the button's list of the servers and their states
	open, listed bool
	// details are the servers whose card shows its projects and messages, by name
	details map[string]bool
	ring    markRing
	// workWords are the words beside the mark, kept while what they say is the same
	workWords kept.Value[workKey, workWords]
}

// New is the servers' view of a fleet and the workspace it serves, closed.
func New(models pane.Models, servers *fleet.Fleet) *Panel {
	return &Panel{models: models, fleet: servers}
}

// LeftOutCount is how many projects of the workspace some server leaves out.
func (panel *Panel) LeftOutCount() int {
	count := 0
	for _, project := range panel.models.Workspace.Projects {
		if panel.fleet.CannotImport(project.Path) != "" {
			count++
		}
	}
	return count
}

// Open shows the servers panel.
func (panel *Panel) Open() { panel.open = true }

// IsOpen tells whether the servers panel shows.
func (panel *Panel) IsOpen() bool { return panel.open }
