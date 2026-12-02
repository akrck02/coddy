// Package usesearch follows the names of the file open: its Navigator goes to their declaration,
// back and forth on the trail, shows what a server says of them, and searches their uses across the
// projects open with Uses: the file's server's, then every place another project holds the name,
// each checked with its own server. It reads the viewer and the fleet it is given, and asks the
// window through its Host only what the window alone knows.
package usesearch

import "github.com/akrck02/coddy/editor/internal/workspace"

// Host is what the navigator and the search of uses ask of the window they run in.
type Host interface {
	// LineOf is a line of a file on disk, from 0, with the unsaved edits of the file open.
	LineOf(path string, line int) string
	// ShowUses shows the uses a search found so far, with its note; opening tells it has just begun.
	ShowUses(search *Search, note string, opening bool)
	// NoteUses says again how a search goes, its uses unchanged.
	NoteUses(note string)
	// Searchable tells whether a project is searched: read, shown and in scope.
	Searchable(project int) bool
	// LeaveFor runs going once the unsaved edits of the file open are kept or dropped, when it
	// leaves for another file; a cancel does nothing.
	LeaveFor(file workspace.FileReference, going func())
	// OpenFileAt opens a file at a line, from 1, and marks the line.
	OpenFileAt(file workspace.FileReference, line int)
}
