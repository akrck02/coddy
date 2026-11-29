package navigation

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// ReferenceOf is the file at a path on disk in the nearest project open, as projects may hold others.
func ReferenceOf(projects []*project.Project, path string) (workspace.FileReference, bool) {
	best, bestLength := -1, 0
	for index, project := range projects {
		relative, err := filepath.Rel(project.Path, path)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			continue
		}
		if len(project.Path) > bestLength {
			best, bestLength = index, len(project.Path)
		}
	}
	if best < 0 {
		return workspace.FileReference{}, false
	}
	relative, _ := filepath.Rel(projects[best].Path, path) // it was worked out above without an error
	return workspace.FileReference{Project: best, Path: filepath.ToSlash(relative)}, true
}

// Declares tells whether a location is the declaration of the name at a place of a file.
func Declares(location languageserver.Location, path string, at languageserver.Position) bool {
	start, end := location.Range.Start, location.Range.End
	return languageserver.PathOf(location.URI) == path && start.Line == at.Line && end.Line == at.Line &&
		start.Character <= at.Character && at.Character <= end.Character
}

// OutsideName names a declaration outside the projects open: its file, or what it is in a library.
func OutsideName(libraries Libraries, uri, path string) string {
	if libraries != nil {
		if name := libraries.NameOf(uri); name != "" {
			return name + ", whose project is not open"
		}
	}
	if path == "" {
		return uri
	}
	return path
}

// placeKey names a place by its file, line and character.
func placeKey(location languageserver.Location) string {
	start := location.Range.Start
	return languageserver.PathOf(location.URI) + ":" + strconv.Itoa(start.Line) + ":" + strconv.Itoa(start.Character)
}
