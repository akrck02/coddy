package navigation

import (
	"github.com/akrck02/coddy/editor/internal/lsp"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
)

// PackedSources finds, among the projects open, the source of a class in a jar: language/jvm's Jars.
type PackedSources interface {
	// SourceOf is the class's source file, and the line (from 0) and character declaring the name.
	SourceOf(projects []*project.Project, packageName, class, name string, jarLine int) (path string, line, column int, found bool)
}

// FromJar turns a location in a jar into the class's source when a project open holds it, and tells
// whether it did.
func FromJar(sources PackedSources, projects []*project.Project, location lsp.Location, name string) (lsp.Location, bool) {
	packageName, class, isJar := lsp.ClassInJar(location.URI)
	if sources == nil || !isJar {
		return location, false
	}
	source, line, column, found := sources.SourceOf(projects, packageName, class, name, location.Range.Start.Line)
	if !found {
		return location, false
	}
	lines := document.Lines(source)
	text := ""
	if len(lines) > 0 {
		text = lines[min(line, len(lines)-1)]
	}
	at := lsp.Position{Line: line, Character: lsp.UTF16Column(text, column)}
	return lsp.Location{URI: lsp.FileURI(source), Range: lsp.Range{Start: at, End: at}}, true
}
