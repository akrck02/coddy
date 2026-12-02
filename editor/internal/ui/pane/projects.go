package pane

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// Projects answers which projects and files are in sight, for the panes and the modes to list
// them, and lists them again when what they list changed. The window gives one through Models.
type Projects interface {
	// Hidden tells whether a project is left out of the lists; ShowEveryProject brings every one
	// back.
	Hidden(project *project.Project) bool
	ShowEveryProject()
	// Shows tells whether a file is in the project entered, if any; Searchable whether the
	// content search looks in a project, by its place.
	Shows(file workspace.FileReference) bool
	Searchable(project int) bool
	// ChangedFiles are the files the development changed, in the order n goes through them.
	ChangedFiles() []workspace.FileReference
	// Relist lists the files again, as what a mode lists changed.
	Relist()
}
