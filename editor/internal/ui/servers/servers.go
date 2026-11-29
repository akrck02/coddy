// Package servers is the window's view of its language servers: the status bar's button, its
// list, and the panel that says what each server does, project by project.
package servers

import (
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
)

// Window is what the servers' button and panel ask of the window.
type Window interface {
	Look() theme.Look
	// LeftOutCount is how many projects of the window some server leaves out.
	LeftOutCount() int
}

// Panel is the servers' button, its list and the panel, and what of them is open.
type Panel struct {
	window Window
	fleet  *fleet.Fleet
	// open shows the panel; listed shows the button's list of the servers and their states
	open, listed bool
	// details are the servers whose card shows its projects and messages, by name
	details map[string]bool
	ring    markRing
	// workWords are the words beside the mark, kept while what they say is the same
	workWords kept.Value[workKey, workWords]
}

// New is the servers' view of a window and its fleet, closed.
func New(window Window, servers *fleet.Fleet) *Panel {
	return &Panel{window: window, fleet: servers}
}

// Open shows the servers panel.
func (panel *Panel) Open() { panel.open = true }

// IsOpen tells whether the servers panel shows.
func (panel *Panel) IsOpen() bool { return panel.open }
