package navigation

import (
	"os"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// A place not confirmed by its server yet (still reading, or none reads its file) is shown at once
// as a probable use when its file surely names the declaration, until its server answers.

// Mentions tells from a file's text alone whether it surely names a declaration (language/jvm's
// Imports: the file is in the declaration's package, or imports it).
type Mentions interface {
	// Names tells whether the text of the file at path names the declaration of name, given the
	// text of the file that declares it.
	Names(path, text, declaration, name string) bool
}

// markProbable keeps the places to check whose file surely names the declaration, reading each file once.
func markProbable(search *Search, mentions Mentions) {
	search.probable = map[string]languageserver.Location{}
	if mentions == nil {
		return
	}
	declared, err := os.ReadFile(languageserver.PathOf(search.declaration.URI))
	if err != nil {
		return
	}
	names := map[string]bool{}
	for _, place := range search.pending {
		if _, read := names[place.path]; !read {
			text, _ := os.ReadFile(place.path) // a file gone names nothing: its place is checked by its server
			names[place.path] = mentions.Names(place.path, string(text), string(declared), search.Name)
		}
		if names[place.path] {
			location := placeLocation(place, search.Name)
			search.probable[placeKey(location)] = location
		}
	}
}

// placeLocation is a place of a file, as long as the name.
func placeLocation(place candidate, name string) languageserver.Location {
	end := place.at
	end.Character += len([]rune(name))
	return languageserver.Location{URI: languageserver.FileURI(place.path), Range: languageserver.Range{Start: place.at, End: end}}
}
