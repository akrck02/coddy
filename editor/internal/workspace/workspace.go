// Package workspace is what the reader has open: folders, projects, bases and documents read. It
// knows nothing of windows; the caller reads projects and files and hands the results back here.
package workspace

import (
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"slices"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/codebase"
)

// Workspace is what is open. Its fields and methods are only touched from one goroutine.
type Workspace struct {
	Folders  []string
	Projects []*codebase.Project
	// Base is compared against by every project without its own ("" for its default branch).
	Base        string
	WorkingTree bool
	// Marked are the version controls to try, in order; a folder is read by the first whose marker it holds.
	Marked    []Marked
	bases     map[string]string // by project path
	heads     map[string]string // a pull request's head commit, by project path
	documents documentCache
}

// Marked is a version control and the file or folder that marks its repositories.
type Marked struct {
	Marker  string
	Control versioncontrol.VersionControl
}

// New is a workspace with nothing open, comparing against base.
func New(base string, workingTree bool) Workspace {
	return Workspace{Base: base, WorkingTree: workingTree, bases: map[string]string{}, heads: map[string]string{}, documents: newDocumentCache(DefaultDocumentMegabytes * bytesPerMegabyte)}
}

// AddFolders adds the repositories inside folders not open yet, unread, and forgets the documents.
func (workspace *Workspace) AddFolders(folders []string) {
	known := map[string]bool{}
	for _, project := range workspace.Projects {
		known[project.Path] = true
	}
	for _, folder := range folders {
		if !slices.Contains(workspace.Folders, folder) {
			workspace.Folders = append(workspace.Folders, folder)
		}
	}
	for _, found := range workspace.discover(folders) {
		if !known[found.path] {
			workspace.Projects = append(workspace.Projects, &codebase.Project{Name: BaseName(found.path), Path: found.path, Control: found.control, Root: found.root})
		}
	}
	sort.SliceStable(workspace.Projects, func(first, second int) bool {
		return strings.ToLower(workspace.Projects[first].Name) < strings.ToLower(workspace.Projects[second].Name)
	})
	workspace.documents.forgetAll()
}

// DocumentMegabytes is how much memory the documents kept may take.
func (workspace *Workspace) DocumentMegabytes() int {
	return workspace.documents.budget / bytesPerMegabyte
}

// SetDocumentMegabytes sets the documents' budget, rounded to a step within its bounds (0 is the
// default), and forgets the least recently opened until they fit.
func (workspace *Workspace) SetDocumentMegabytes(megabytes int) {
	workspace.documents.setBudget(budgetOf(megabytes) * bytesPerMegabyte)
}

// budgetOf rounds a budget asked to one a person may choose.
func budgetOf(megabytes int) int {
	if megabytes <= 0 {
		return DefaultDocumentMegabytes
	}
	stepped := (megabytes + DocumentMegabytesStep/2) / DocumentMegabytesStep * DocumentMegabytesStep
	return min(max(stepped, DocumentMegabytesLeast), DocumentMegabytesMost)
}

// DocumentUse is how many documents are kept, and about how many bytes they take.
func (workspace *Workspace) DocumentUse() (documents, bytes int) {
	return workspace.documents.order.Len(), workspace.documents.used
}

// Clear forgets every folder, project and document.
func (workspace *Workspace) Clear() {
	workspace.Projects = nil
	workspace.Folders = nil
	workspace.documents.forgetAll()
}

// Unread empties the project at index, to be read again, and returns its path.
func (workspace *Workspace) Unread(index int) string {
	project := workspace.Projects[index]
	workspace.Projects[index] = &codebase.Project{Name: project.Name, Path: project.Path, Control: project.Control, Root: project.Root}
	return project.Path
}

// Loaded replaces the project at its path with one just read, and forgets its documents.
func (workspace *Workspace) Loaded(loaded *codebase.Project) {
	for position, current := range workspace.Projects {
		if current.Path == loaded.Path {
			loaded.Root = current.Root // the workspace knows where it was found, not the reading
			workspace.Projects[position] = loaded
		}
	}
	workspace.documents.forgetWhere(func(reference codebase.FileReference) bool {
		return reference.Project < len(workspace.Projects) && workspace.Projects[reference.Project].Path == loaded.Path
	})
}

// BaseName is the last part of a path: the name of a folder or a file.
func BaseName(path string) string {
	path = strings.TrimRight(path, "/")
	return path[strings.LastIndexByte(path, '/')+1:]
}
