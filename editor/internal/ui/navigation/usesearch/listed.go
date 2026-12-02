package usesearch

import (
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// Listed are the uses a search found so far, as the finder lists them.
func (uses *Uses) Listed(search *Search) []finder.Use {
	var listed []finder.Use
	for _, location := range search.found {
		if use, found := uses.finderUseOf(location); found {
			listed = append(listed, use)
		}
	}
	return listed
}

// finderUseOf is a place a server gave as a use listed in the finder, when it is in a project open.
func (uses *Uses) finderUseOf(location languageserver.Location) (finder.Use, bool) {
	use, text, found := uses.placeOf(location)
	if !found {
		return finder.Use{}, false
	}
	byteColumn := len(string([]rune(text)[:min(use.Start, len([]rune(text)))]))
	return finder.Use{Project: use.File.Project, Path: use.File.Path, Line: use.Line,
		Column: byteColumn, Length: use.End - use.Start, Text: text}, true
}

// ModeUses are a search's uses as the uses mode keeps them, the probable ones included.
func (uses *Uses) ModeUses(search *Search) []mode.Use {
	var found []mode.Use
	for _, location := range search.found {
		if use, known := uses.ModeUseOf(location); known {
			found = append(found, use)
		}
	}
	for key, location := range search.probable {
		if _, confirmed := search.found[key]; confirmed {
			continue
		}
		if use, known := uses.ModeUseOf(location); known {
			use.Probable = true
			found = append(found, use)
		}
	}
	return found
}

// ModeUseOf is a place a server gave as a use of the uses mode, when it is in a project open.
func (uses *Uses) ModeUseOf(location languageserver.Location) (mode.Use, bool) {
	use, _, found := uses.placeOf(location)
	return use, found
}

// placeOf is a place a server gave, in characters of its line, and the line's text, when the
// place is in a project open. A place over several lines ends where it starts.
func (uses *Uses) placeOf(location languageserver.Location) (use mode.Use, text string, found bool) {
	path := languageserver.PathOf(location.URI)
	reference, found := workspace.ReferenceOf(uses.workspace.Projects, path)
	if !found {
		return mode.Use{}, "", false
	}
	start, end := location.Range.Start, location.Range.End
	text = navigation.LineOf(uses.viewer, path, start.Line)
	column := languageserver.CharacterColumn(text, start.Character)
	last := column
	if end.Line == start.Line {
		last = languageserver.CharacterColumn(text, end.Character)
	}
	return mode.Use{File: reference, Line: start.Line + 1, Start: column, End: last}, text, true
}
