// Package workspace is what the reader has open: folders, projects, bases and documents read. It
// knows nothing of windows; the caller reads projects and files and hands the results back here.
package workspace

import (
	"slices"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
)

// Workspace is what is open. Its fields and methods are only touched from one goroutine.
type Workspace struct {
	Folders  []string
	Projects []*project.Project
	// Base is compared against by every project without its own ("" for its default branch).
	Base        string
	WorkingTree bool
	// Marked are the version controls to try, in order; a folder is read by the first whose marker it holds.
	Marked    []Marked
	bases     map[string]string      // by project path
	reviews   map[string]pullRequest // the pull request reviewed, by project path
	documents documentCache
	// declared are what each project's files declare under their own names, by project path and file
	declared map[string]map[string]tree.Declaration
	reading  int // how many projects are being read
}

// StartReading notes that a project is being read; DoneReading, that a reading ended, however.
func (workspace *Workspace) StartReading() { workspace.reading++ }

// DoneReading notes that a reading ended, read or replaced by a newer one.
func (workspace *Workspace) DoneReading() { workspace.reading-- }

// Reading is how many projects are being read.
func (workspace *Workspace) Reading() int { return workspace.reading }

// Marked is a version control and the file or folder that marks its repositories.
type Marked struct {
	Marker  string
	Control versioncontrol.VersionControl
}

// New is a workspace with nothing open, comparing against base.
func New(base string, workingTree bool) Workspace {
	return Workspace{Base: base, WorkingTree: workingTree, bases: map[string]string{}, reviews: map[string]pullRequest{}, declared: map[string]map[string]tree.Declaration{}, documents: newDocumentCache(DefaultDocumentMegabytes * bytesPerMegabyte)}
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
		if !known[found.Path] {
			workspace.Projects = append(workspace.Projects, found)
		}
	}
	sort.SliceStable(workspace.Projects, func(first, second int) bool {
		return strings.ToLower(workspace.Projects[first].Name) < strings.ToLower(workspace.Projects[second].Name)
	})
	workspace.documents.forgetAll()
}

// Clear forgets every folder, project and document.
func (workspace *Workspace) Clear() {
	workspace.Projects = nil
	workspace.Folders = nil
	workspace.documents.forgetAll()
	clear(workspace.declared)
}

// ProjectIndex is where the project of a path is among those open, -1 when none is.
func (workspace *Workspace) ProjectIndex(path string) int {
	for index, project := range workspace.Projects {
		if project.Path == path {
			return index
		}
	}
	return -1
}

// Unread empties the project at index, to be read again, and returns its path.
func (workspace *Workspace) Unread(index int) string {
	previous := workspace.Projects[index]
	workspace.Projects[index] = unread(previous.Path, previous.Control)
	workspace.Projects[index].Name, workspace.Projects[index].Root = previous.Name, previous.Root
	return previous.Path
}

// unread is a project not read yet: its folder and the version control that reads it.
func unread(path string, control versioncontrol.VersionControl) *project.Project {
	return &project.Project{Name: BaseName(path), Path: path, Control: control}
}

// Loaded replaces the project at its path with one just read, and forgets its documents.
func (workspace *Workspace) Loaded(loaded *project.Project) {
	for position, current := range workspace.Projects {
		if current.Path == loaded.Path {
			loaded.Root = current.Root // the workspace knows where it was found, not the reading
			workspace.Projects[position] = loaded
		}
	}
	delete(workspace.declared, loaded.Path)
	workspace.documents.forgetWhere(func(reference FileReference) bool {
		return reference.Project < len(workspace.Projects) && workspace.Projects[reference.Project].Path == loaded.Path
	})
}

// BaseName is the last part of a path: the name of a folder or a file.
func BaseName(path string) string {
	path = strings.TrimRight(path, "/")
	return path[strings.LastIndexByte(path, '/')+1:]
}
