package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
)

// Read is a document read off the interface's goroutine, to hand to Keep.
type Read struct {
	Reference FileReference
	Document  *document.Document
	stamp     diskStamp
	bytes     int // about how much memory it takes, once kept
}

// diskStamp is a file's state on disk: one stat, cheap enough to check on each opening.
type diskStamp struct {
	modified time.Time
	size     int64
}

func stampOf(projectPath, path string) diskStamp {
	information, err := os.Stat(filepath.Join(projectPath, filepath.FromSlash(path)))
	if err != nil {
		return diskStamp{} // reading the file reports the error, not this
	}
	return diskStamp{modified: information.ModTime(), size: information.Size()}
}

// ReadDocument reads a file's document on any goroutine. It stamps the file first, so a change
// written while reading is seen on the next opening.
func ReadDocument(project *project.Project, reference FileReference, workingTree bool) Read {
	stamp := stampOf(project.Path, reference.Path)
	document := document.Open(project, reference.Path, workingTree)
	return Read{Reference: reference, Document: document, stamp: stamp}
}

// Keep remembers a document, forgetting the least recently opened past the budget.
func (workspace *Workspace) Keep(read Read) { workspace.documents.keep(read) }

// Document is the document of a file already read, unless the file changed on disk since.
func (workspace *Workspace) Document(reference FileReference) (*document.Document, bool) {
	if reference.Project < 0 || reference.Project >= len(workspace.Projects) {
		return nil, false
	}
	return workspace.documents.take(reference, stampOf(workspace.Projects[reference.Project].Path, reference.Path))
}

// Forget forgets the document of one file, so it is read again.
func (workspace *Workspace) Forget(reference FileReference) {
	workspace.documents.forget(reference)
}

// ForgetDocuments forgets every document, so they are read again.
func (workspace *Workspace) ForgetDocuments() { workspace.documents.forgetAll() }

// FileReference names a file of the workspace: its project's index and its path in it.
type FileReference struct {
	Project int
	Path    string
}

// ReferenceOf is the file at a path on disk in the nearest project open, as projects may hold others.
func ReferenceOf(projects []*project.Project, path string) (FileReference, bool) {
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
		return FileReference{}, false
	}
	relative, _ := filepath.Rel(projects[best].Path, path) // it was worked out above without an error
	return FileReference{Project: best, Path: filepath.ToSlash(relative)}, true
}
