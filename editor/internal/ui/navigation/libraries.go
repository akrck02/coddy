package navigation

import (
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
)

// Libraries knows the places a server points into a library the projects depend on (language/jvm's
// Jars): in a workspace of many repositories, each is often the others' library.
type Libraries interface {
	// SourceOf is, among the projects, the source of what a library's location declares: its file,
	// and the line (from 0) and character where the name is declared.
	SourceOf(projects []*project.Project, uri, name string, line int) (path string, sourceLine, column int, found bool)
	// NameOf names a library's location for a person ("org.sea.Wave in a jar"); "" when it is in none.
	NameOf(uri string) string
}

// FromLibrary turns a location in a library into its source when a project open holds it, and
// tells whether it did.
func FromLibrary(libraries Libraries, projects []*project.Project, location languageserver.Location, name string) (languageserver.Location, bool) {
	if libraries == nil {
		return location, false
	}
	source, line, column, found := libraries.SourceOf(projects, location.URI, name, location.Range.Start.Line)
	if !found {
		return location, false
	}
	lines := document.Lines(source)
	text := ""
	if len(lines) > 0 {
		text = lines[min(line, len(lines)-1)]
	}
	at := languageserver.Position{Line: line, Character: languageserver.UTF16Column(text, column)}
	return languageserver.Location{URI: languageserver.FileURI(source), Range: languageserver.Range{Start: at, End: at}}, true
}
