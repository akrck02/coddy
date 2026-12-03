package pane

import "github.com/akrck02/coddy/editor/internal/workspace"

// Opened answers which file the viewer shows, for the other panes to mark it. The window gives
// one to every pane through Models.
type Opened struct {
	// Shown is the file the viewer shows, if one is; Unsaved tells whether it has edits not saved.
	Shown   func() (file workspace.FileReference, open bool)
	Unsaved func() bool
}

// Is tells whether a file is the one the viewer shows.
func (opened *Opened) Is(file workspace.FileReference) bool {
	shown, open := opened.Shown()
	return open && shown == file
}

// HasUnsaved tells whether a file is the one shown, with edits not saved.
func (opened *Opened) HasUnsaved(file workspace.FileReference) bool {
	return opened.Is(file) && opened.Unsaved()
}
