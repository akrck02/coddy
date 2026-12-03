package workspace

import "github.com/akrck02/coddy/editor/internal/project"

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

// pullRequest is a pull request reviewed in a project: the head compared, and its comments by file
// and line, as the viewer shows them.
type pullRequest struct {
	head     string
	comments map[string]map[int]string
}

// SetBase compares one project against base from its next reading, no longer a pull request's head.
func (workspace *Workspace) SetBase(path, base string) {
	workspace.bases[path] = base
	delete(workspace.reviews, path)
}

// SetReview compares a pull request's head against base from the next reading, keeps its comments
// by file and line, and forgets the documents.
func (workspace *Workspace) SetReview(path, head, base string, comments map[string]map[int]string) {
	workspace.bases[path] = base
	workspace.reviews[path] = pullRequest{head: head, comments: comments}
	workspace.Documents.forgetAll()
}

// ReviewComments are the comments, by line, of the pull request reviewed in a project on one of
// its files; none when the project is not under review.
func (workspace *Workspace) ReviewComments(path, file string) map[int]string {
	return workspace.reviews[path].comments[file]
}

// SetBaseForAll compares every project against base, forgetting single projects' bases and the documents.
func (workspace *Workspace) SetBaseForAll(base string) {
	workspace.Base = base
	clear(workspace.bases)
	clear(workspace.reviews)
	workspace.Documents.forgetAll()
}

// ToggleWorkingTree switches counting uncommitted changes, forgets the documents, and returns the new state.
func (workspace *Workspace) ToggleWorkingTree() bool {
	workspace.WorkingTree = !workspace.WorkingTree
	workspace.Documents.forgetAll()
	return workspace.WorkingTree
}

// LoadOptions are how a project is read.
func (workspace *Workspace) LoadOptions(path string) project.LoadOptions {
	options := project.LoadOptions{Base: workspace.BaseFor(path), WorkingTree: workspace.WorkingTree, Head: workspace.reviews[path].head}
	for _, project := range workspace.Projects {
		if project.Path == path {
			options.Control = project.Control
		}
	}
	return options
}
