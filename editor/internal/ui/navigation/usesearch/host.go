// Package usesearch finds the uses of a name across the projects open: the file's server's, then
// every place another project holds the name, each checked with its own server. It asks the window
// through its Host, and imports no pane.
package usesearch

import (
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
)

// Host is what the search of uses asks of the window it runs in.
type Host interface {
	// Projects are the projects open, in the sidebar's order.
	Projects() []*project.Project
	// LineOf is a line of a file on disk, from 0, with the unsaved edits of the file open.
	LineOf(path string, line int) string
	// ClientFor is the running server of a file, by key; reads tells whether any server reads it,
	// client is nil while it starts.
	ClientFor(project, path string) (client *languageserver.Client, key string, reads bool)
	// ShowUses shows the uses a search found so far, with its note; opening tells it has just begun.
	ShowUses(search *Search, note string, opening bool)
	// NoteUses says again how a search goes, its uses unchanged.
	NoteUses(note string)
}
