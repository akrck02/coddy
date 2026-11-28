package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// classKind is what a class file declares under its own name, once read. A file not read
// yet is asked for, to be read in the background with the others asked for in the same frame.
func (application *Window) classKind(reference codebase.FileReference) language.ClassKind {
	project := application.workspace.Projects[reference.Project]
	if application.settings.ReadClassKind == nil || !language.IsClassFile(reference.Path) {
		return language.UnknownKind
	}
	if change, changed := project.ChangeOf(reference.Path); changed && change.Status == versioncontrol.Deleted {
		return language.UnknownKind // not on disk to read
	}
	if kind, known := application.classKinds[reference]; known {
		return kind
	}
	if application.settings.Synchronous { // one frame only: read it now
		kind := application.settings.ReadClassKind(project.Path, reference.Path)
		application.classKinds[reference] = kind
		return kind
	}
	application.classKinds[reference] = language.UnknownKind
	application.kindsWanted = append(application.kindsWanted, reference)
	return language.UnknownKind
}

// readClassKinds reads, on another goroutine, the files whose kind the last frame asked for.
func (application *Window) readClassKinds() {
	if len(application.kindsWanted) == 0 {
		return
	}
	wanted := application.kindsWanted
	application.kindsWanted = nil
	read := application.settings.ReadClassKind
	paths := make([]string, len(wanted))
	for index, reference := range wanted {
		paths[index] = application.workspace.Projects[reference.Project].Path
	}
	application.work.Run("", func(context.Context) func() {
		kinds := make([]language.ClassKind, len(wanted))
		for index, reference := range wanted {
			kinds[index] = read(paths[index], reference.Path)
		}
		return func() {
			for index, reference := range wanted {
				if reference.Project < len(application.workspace.Projects) && application.workspace.Projects[reference.Project].Path == paths[index] {
					application.classKinds[reference] = kinds[index]
				}
			}
		}
	})
}

// forgetClassKinds forgets what a project's files declare, when it is read again.
func (application *Window) forgetClassKinds(path string) {
	for reference := range application.classKinds {
		if reference.Project >= len(application.workspace.Projects) || application.workspace.Projects[reference.Project].Path == path {
			delete(application.classKinds, reference)
		}
	}
}
