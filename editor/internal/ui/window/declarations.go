package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// headSize is how much of a file is read to find what it declares; it nearly always fits.
const headSize = 24 * 1024

// declaration is what a file declares under its own name, once read; a file not read yet is asked for.
func (application *Window) declaration(reference workspace.FileReference) (tree.Declaration, bool) {
	project := application.workspace.Projects[reference.Project]
	reader := application.settings.Declarations
	if reader == nil || !reader.Reads(reference.Path) {
		return tree.Declaration{}, false
	}
	if change, changed := project.ChangeOf(reference.Path); changed && change.Status == versioncontrol.Deleted {
		return tree.Declaration{}, false // not on disk to read
	}
	if declared, known := application.declarations[reference]; known {
		return declared, declared.Letter != ""
	}
	if application.settings.Synchronous { // one frame only: read it now
		declared := readDeclaration(reader, project.Path, reference.Path)
		application.declarations[reference] = declared
		return declared, declared.Letter != ""
	}
	application.declarations[reference] = tree.Declaration{}
	application.declarationsWanted = append(application.declarationsWanted, reference)
	return tree.Declaration{}, false
}

// readDeclaration reads the start of a file on disk and what it declares; none when unreadable.
func readDeclaration(reader tree.Declarations, folder, path string) tree.Declaration {
	content, err := versioncontrol.ReadOnDisk(folder, path)
	if err != nil {
		return tree.Declaration{} // a file gone or unreadable shows as a plain file
	}
	declared, _ := reader.Declared(path, content[:min(len(content), headSize)]) // none is the zero Declaration
	return declared
}

// readDeclarations reads, on another goroutine, the files whose declaration the last frame asked for.
func (application *Window) readDeclarations() {
	if len(application.declarationsWanted) == 0 {
		return
	}
	wanted := application.declarationsWanted
	application.declarationsWanted = nil
	reader := application.settings.Declarations
	paths := make([]string, len(wanted))
	for index, reference := range wanted {
		paths[index] = application.workspace.Projects[reference.Project].Path
	}
	application.work.Run("", func(context.Context) func() {
		declared := make([]tree.Declaration, len(wanted))
		for index, reference := range wanted {
			declared[index] = readDeclaration(reader, paths[index], reference.Path)
		}
		return func() {
			for index, reference := range wanted {
				if reference.Project < len(application.workspace.Projects) && application.workspace.Projects[reference.Project].Path == paths[index] {
					application.declarations[reference] = declared[index]
				}
			}
		}
	})
}

// forgetDeclarations forgets what a project's files declare, when it is read again.
func (application *Window) forgetDeclarations(path string) {
	for reference := range application.declarations {
		if reference.Project >= len(application.workspace.Projects) || application.workspace.Projects[reference.Project].Path == path {
			delete(application.declarations, reference)
		}
	}
}
