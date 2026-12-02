// Package declarations reads what files declare under their own names, for the sidebar to show
// them by it: in the background the first time a file is asked for, kept in the workspace after.
package declarations

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// headSize is how much of a file is read to find what it declares, in bytes; it nearly always fits.
const headSize = 24 * 1024

// Reader reads what files declare with a language's reader, made with New.
type Reader struct {
	reader    tree.Declarations
	workspace *workspace.Workspace
	work      *work.Queue
	// wanted are the files asked for since the last ReadWanted
	wanted []workspace.FileReference
}

// New is a reader of what the workspace's files declare, read on the queue.
func New(reader tree.Declarations, opened *workspace.Workspace, queue *work.Queue) *Reader {
	return &Reader{reader: reader, workspace: opened, work: queue}
}

// Declaration is what a file declares under its own name, once read; a file not read yet is asked
// for, and read at once on a synchronous queue.
func (reader *Reader) Declaration(reference workspace.FileReference) (tree.Declaration, bool) {
	project := reader.workspace.Projects[reference.Project]
	if !reader.reader.Reads(reference.Path) {
		return tree.Declaration{}, false
	}
	if change, changed := project.ChangeOf(reference.Path); changed && change.Status == versioncontrol.Deleted {
		return tree.Declaration{}, false // not on disk to read
	}
	if declared, known := reader.workspace.Declared(project.Path, reference.Path); known {
		return declared, declared.Letter != ""
	}
	if reader.work.Synchronous() { // one frame only: read it now
		declared := readDeclaration(reader.reader, project.Path, reference.Path)
		reader.workspace.KeepDeclaration(project.Path, reference.Path, declared)
		return declared, declared.Letter != ""
	}
	reader.workspace.KeepDeclaration(project.Path, reference.Path, tree.Declaration{})
	reader.wanted = append(reader.wanted, reference)
	return tree.Declaration{}, false
}

// ReadingDeclarations tells whether files asked for wait to be read.
func (reader *Reader) ReadingDeclarations() bool { return len(reader.wanted) > 0 }

// ReadWanted reads, on another goroutine, the files asked for since it was last called.
func (reader *Reader) ReadWanted() {
	if len(reader.wanted) == 0 {
		return
	}
	wanted := reader.wanted
	reader.wanted = nil
	paths := make([]string, len(wanted))
	for index, reference := range wanted {
		paths[index] = reader.workspace.Projects[reference.Project].Path
	}
	reader.work.Run("", func(context.Context) func() {
		declared := make([]tree.Declaration, len(wanted))
		for index, reference := range wanted {
			declared[index] = readDeclaration(reader.reader, paths[index], reference.Path)
		}
		return func() {
			for index, reference := range wanted {
				reader.workspace.KeepDeclaration(paths[index], reference.Path, declared[index])
			}
		}
	})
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
