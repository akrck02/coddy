package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// listing is every file the finder can open and every changed file in the sidebar's order,
// listed again only when the projects change.
type listing struct {
	candidates []finder.Candidate
	changed    []workspace.FileReference
}

// relist lists the files of the projects that are not hidden.
func (files *listing) relist(projects []*project.Project, hidden func(*project.Project) bool) {
	files.candidates = files.candidates[:0]
	files.changed = files.changed[:0]
	for index, each := range projects {
		if hidden(each) {
			continue
		}
		for _, path := range each.Files {
			_, changed := each.ChangeOf(path)
			files.candidates = append(files.candidates, finder.Candidate{
				Project: index, Path: path, Label: each.Name + "/" + path, Changed: changed,
			})
		}
		tree.Build(each.ChangedPaths(), nil).Walk(func(path string) {
			files.changed = append(files.changed, workspace.FileReference{Project: index, Path: path})
		})
	}
}

// byLabel finds the file named as "project/path/in/it".
func (files *listing) byLabel(label string) (workspace.FileReference, bool) {
	for _, candidate := range files.candidates {
		if candidate.Label == label {
			return workspace.FileReference{Project: candidate.Project, Path: candidate.Path}, true
		}
	}
	return workspace.FileReference{}, false
}

// nextChanged is the changed file step places after current among those kept, going round at
// the ends; with no current file open, the first going forwards or the last going back.
func (files *listing) nextChanged(current workspace.FileReference, open bool, step int, kept func(workspace.FileReference) bool) (workspace.FileReference, bool) {
	var order []workspace.FileReference
	for _, reference := range files.changed {
		if kept(reference) {
			order = append(order, reference)
		}
	}
	if len(order) == 0 {
		return workspace.FileReference{}, false
	}
	place := -1
	for index, reference := range order {
		if open && reference == current {
			place = index
			break
		}
	}
	next := place + step
	if place < 0 && step < 0 {
		next = len(order) - 1
	}
	return order[(next+len(order))%len(order)], true
}
