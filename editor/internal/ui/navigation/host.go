// Package navigation follows names through the code: declarations, the trail back, hovers and uses
// across the projects open. It asks the servers through its Host, and imports no pane.
package navigation

import (
	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/lsp"
)

// Host is what navigation asks of the window it runs in.
type Host interface {
	// Projects are the projects open, in the sidebar's order.
	Projects() []*codebase.Project
	// LineOf is a line of a file on disk, from 0, with the unsaved edits of the file open.
	LineOf(path string, line int) string
	// ClientFor is the running server of a file, by key; reads tells whether any server reads it,
	// client is nil while it starts.
	ClientFor(project, path string) (client *lsp.Client, key string, reads bool)
	// ShowUses shows the uses a search found so far, with its note; opening tells it has just begun.
	ShowUses(search *Search, note string, opening bool)
	// NoteUses says again how a search goes, its uses unchanged.
	NoteUses(note string)
}
