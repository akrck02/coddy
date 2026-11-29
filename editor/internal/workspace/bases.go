package workspace

import "github.com/akrck02/coddy/editor/internal/codebase"

// BaseOf is the base chosen for one project, and whether one was.
func (workspace *Workspace) BaseOf(path string) (string, bool) {
	base, chosen := workspace.bases[path]
	return base, chosen
}

// BaseFor is what a project is compared against: its own base, or the one for all.
func (workspace *Workspace) BaseFor(path string) string {
	if base, chosen := workspace.bases[path]; chosen {
		return base
	}
	return workspace.Base
}

// SetBase compares one project against base from its next reading, no longer a pull request's head.
func (workspace *Workspace) SetBase(path, base string) {
	workspace.bases[path] = base
	delete(workspace.heads, path)
}

// SetReview compares a pull request's head against base from the next reading, and forgets the documents.
func (workspace *Workspace) SetReview(path, head, base string) {
	workspace.bases[path] = base
	workspace.heads[path] = head
	workspace.documents.forgetAll()
}

// SetBaseForAll compares every project against base, forgetting single projects' bases and the documents.
func (workspace *Workspace) SetBaseForAll(base string) {
	workspace.Base = base
	clear(workspace.bases)
	clear(workspace.heads)
	workspace.documents.forgetAll()
}

// ToggleWorkingTree switches counting uncommitted changes, forgets the documents, and returns the new state.
func (workspace *Workspace) ToggleWorkingTree() bool {
	workspace.WorkingTree = !workspace.WorkingTree
	workspace.documents.forgetAll()
	return workspace.WorkingTree
}

// LoadOptions are how a project is read.
func (workspace *Workspace) LoadOptions(path string) codebase.LoadOptions {
	options := codebase.LoadOptions{Base: workspace.BaseFor(path), WorkingTree: workspace.WorkingTree, Head: workspace.heads[path]}
	for _, project := range workspace.Projects {
		if project.Path == path {
			options.Control = project.Control
		}
	}
	return options
}
