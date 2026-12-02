// Package usesearch finds the uses of a name across the projects open: the file's server's, then
// every place another project holds the name, each checked with its own server, and who uses the
// declaration a use is in. It reads the viewer and the fleet it is given, and asks the window
// through its Host only what the window alone does.
package usesearch

// Host is what the search of uses asks of the window it runs in.
type Host interface {
	// ShowUses shows the uses a search found so far, with its note; opening tells it has just begun.
	ShowUses(search *Search, note string, opening bool)
	// NoteUses says again how a search goes, its uses unchanged.
	NoteUses(note string)
	// Searchable tells whether a project is searched: read, shown and in scope.
	Searchable(project int) bool
}
