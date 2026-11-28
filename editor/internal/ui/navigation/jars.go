package navigation

import (
	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/lsp"
)

// PackedSources finds, among the projects open, the source of a class a server points into a
// packed dependency (a jar): language/jvm's Jars.
type PackedSources interface {
	// SourceOf is the file of the class's source, and the line (from 0) and character where the
	// name is declared in it.
	SourceOf(projects []*codebase.Project, packageName, class, name string, jarLine int) (path string, line, column int, found bool)
}

// FromJar turns a location in a jar into the class's source when a project open holds it, and
// tells whether it did. Without sources to look in, a location stays where it is.
func FromJar(sources PackedSources, projects []*codebase.Project, location lsp.Location, name string) (lsp.Location, bool) {
	packageName, class, isJar := lsp.ClassInJar(location.URI)
	if sources == nil || !isJar {
		return location, false
	}
	source, line, column, found := sources.SourceOf(projects, packageName, class, name, location.Range.Start.Line)
	if !found {
		return location, false
	}
	lines := codebase.LinesOfFile(source)
	text := ""
	if len(lines) > 0 {
		text = lines[min(line, len(lines)-1)]
	}
	at := lsp.Position{Line: line, Character: lsp.UTF16Column(text, column)}
	return lsp.Location{URI: lsp.FileURI(source), Range: lsp.Range{Start: at, End: at}}, true
}
