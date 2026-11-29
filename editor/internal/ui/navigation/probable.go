package navigation

import (
	"os"
	"regexp"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/lsp"
)

// A place not confirmed by its server yet (still reading, or none reads its file) is shown at once
// as a probable use when its file surely names the declaration, until its server answers.

// packageLine is a Java or Kotlin file's package.
var packageLine = regexp.MustCompile(`(?m)^\s*package\s+([\w.]+)`)

// packageOf is the package a file's text declares, "" for none.
func packageOf(text string) string {
	if found := packageLine.FindStringSubmatch(text); found != nil {
		return found[1]
	}
	return ""
}

// namesDeclaration tells whether a file's text surely names a declaration: imports it or its package, or is in it.
func namesDeclaration(text, declaredIn, name string) bool {
	if declaredIn == "" {
		return false
	}
	if packageOf(text) == declaredIn {
		return true
	}
	imported := regexp.MustCompile(`(?m)^\s*import\s+(?:static\s+)?` + regexp.QuoteMeta(declaredIn) +
		`\.(?:` + regexp.QuoteMeta(name) + `\b|\*)`)
	return imported.MatchString(text)
}

// markProbable keeps the places to check whose file surely names the declaration, reading each file once.
func markProbable(search *Search) {
	search.probable = map[string]lsp.Location{}
	declared, err := os.ReadFile(lsp.PathOf(search.declaration.URI))
	if err != nil {
		return
	}
	declaredIn := packageOf(string(declared))
	names := map[string]bool{}
	for _, place := range search.pending {
		if _, read := names[place.path]; !read {
			text, _ := os.ReadFile(place.path) // a file gone names nothing: its place is checked by its server
			names[place.path] = language.IsJVM(place.path) && namesDeclaration(string(text), declaredIn, search.Name)
		}
		if names[place.path] {
			location := placeLocation(place, search.Name)
			search.probable[placeKey(location)] = location
		}
	}
}

// placeLocation is a place of a file, as long as the name.
func placeLocation(place candidate, name string) lsp.Location {
	end := place.at
	end.Character += len([]rune(name))
	return lsp.Location{URI: lsp.FileURI(place.path), Range: lsp.Range{Start: place.at, End: end}}
}
