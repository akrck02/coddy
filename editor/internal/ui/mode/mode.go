// Package mode says what a mode of the reader is: one way of looking at the workspace. Modes
// implement Mode and reach the window through Window, so neither imports the other.
package mode

import (
	"context"
	"github.com/akrck02/coddy/editor/internal/project/diff"

	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/workspace"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
)

// Mode is one way of looking at the workspace: which files are listed, how a changed file opens
// and what each row shows. What only some modes do is an interface of its own, checked once.
type Mode interface {
	sidebar.Listing
	Icon() string
	// Description is the rail's tooltip: the mode's name, its key and what it is for.
	Description() string
	// Start gives the mode the window it works in, once, before the first frame.
	Start(window Window)
	ShowsChanges() bool // opens a changed file on its changes, not whole
}

// WithFileButton is a mode that puts a button in the viewer's header, such as Viewed; pressing it
// is pressing the file's mark (sidebar.Presser).
type WithFileButton interface {
	sidebar.Presser
	// FileButton is the mode's button for a file; shown is false when the file has none.
	FileButton(file workspace.FileReference) (button viewer.Button, shown bool)
}

// WithProgress is a mode with work to count, shown in the status bar whatever mode is on.
type WithProgress interface {
	// Progress is how far the mode's work has gone; a total of 0 shows nothing.
	Progress() (done, total int)
}

// WithPage is a mode that shows a page of its own while no file is open.
type WithPage interface {
	// BuildInsteadOfAFile builds the page and tells whether it had anything to show.
	BuildInsteadOfAFile(context *ui.Context) bool
}

// WithBindings is a mode with actions and keys of its own. They run only while it is on, before
// the window's own; their IDs need be unique only among the mode's.
type WithBindings interface {
	Bindings() []shortcut.Binding
}

// Use is a place a name is used: a line of a file, from 1, and the characters of the name in it.
type Use struct {
	File       workspace.FileReference
	Line       int
	Start, End int
	// Probable is a place no server confirmed yet, whose file names the declaration for sure
	Probable bool
}

// UsesHolder is a mode that shows the uses of a name the window searches (⌥F7): the window gives
// it the uses as they are found, and asks it which to mark in a file.
type UsesHolder interface {
	Mode
	// SetUses gives the uses of a name found so far, in the order to go through them, and a note
	// on how the search goes; home is the project the name was asked in.
	SetUses(name string, home int, uses []Use, note string)
	// SetUsesNote says again how the search goes, the uses unchanged.
	SetUsesNote(note string)
	// UsesIn are the uses of a file to mark, by line from 1.
	UsesIn(file workspace.FileReference) map[int][]diff.Span
}

// Cover is a mode that may show something of its own over the viewer, such as a graph;
// BuildOverViewer tells whether it did.
type Cover interface {
	BuildOverViewer(context *ui.Context) bool
	// Covers tells whether the mode shows something over the viewer now.
	Covers() bool
}

// Window is what a mode needs from the window it works in.
type Window interface {
	Look() theme.Look
	Projects() []*project.Project
	// Hidden tells whether a project is left out of the lists.
	Hidden(project *project.Project) bool
	// ChangedFiles are the files the development changed, in the order n goes through them;
	// Shows tells whether one is in the project entered, if any.
	ChangedFiles() []workspace.FileReference
	Shows(file workspace.FileReference) bool
	// Reveal opens a file and shows it in the sidebar; FocusViewer gives it the keyboard.
	Reveal(file workspace.FileReference)
	FocusViewer()
	// Target is the file a key acts on: the one selected in the sidebar while it has the
	// keyboard, else the one open; inViewer tells whether it is the one open.
	Target() (file workspace.FileReference, inViewer bool, found bool)
	Loading() bool
	// Toast shows a short note at the bottom of the window.
	Toast(words string)
	// RevealLine opens a file at a line, from 1, marked, and shows it in the sidebar.
	RevealLine(file workspace.FileReference, line int)
	// Relist lists the files again, as what the mode lists changed.
	Relist()
	// Keys are the frame's keys and pointer, for a mode that draws something of its own.
	Keys() pane.Keys
	// OwnBinding is one of the mode's declared actions, by its ID, with the chosen profile's keys.
	OwnBinding(id string) shortcut.Binding
	// Run starts background work under a key, replacing the work under that key still running;
	// what it returns runs on the interface's goroutine.
	Run(key string, do func(stop context.Context) func())
}
