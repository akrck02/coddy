package sidebar

import (
	"slices"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
)

// keptFilters is how many recent filters keep their trees: each letter typed is a new filter, and a
// few still make Backspace instant.
const keptFilters = 4

// treeKey is what a project's tree depends on: the mode, the changes-only filter, and a choosing filter.
type treeKey struct {
	project int
	mode    string
	changed bool
	filter  string
	nested  bool // the places of the projects found in a plain folder are in its tree
}

// tree is a project's listed tree, kept until Invalidate or until its filter is among the oldest.
func (sidebar *Sidebar) tree(window Window, project int) *tree.Folder {
	model := window.Projects()[project]
	key := treeKey{project, sidebar.listing.Name(), sidebar.listsChangesOnly(), "", sidebar.nesting[model.Path]}
	if sidebar.filtersFiles(window, project) {
		key.filter = sidebar.Filter
	}
	if folder, built := sidebar.trees[key]; built {
		return folder
	}
	isChanged := func(path string) bool { _, changed := model.ChangeOf(path); return changed }
	paths := sidebar.listedPaths(model, project)
	if key.filter != "" {
		paths = sidebar.found(paths)
		sidebar.keepFilter(key.filter)
	}
	var folder *tree.Folder
	if key.nested {
		folder = tree.BuildAround(paths, sidebar.placesIn(window, model), isChanged)
	} else {
		folder = tree.LayoutOf(sidebar.Layouts, model.Files).Tree(paths, isChanged)
	}
	sidebar.trees[key] = folder
	return folder
}

// listedPaths are a project's paths the listing shows before any filter, less deleted ones if hidden.
func (sidebar *Sidebar) listedPaths(model *project.Project, project int) []string {
	paths := model.Files
	if sidebar.listsChangesOnly() {
		paths = model.ChangedPaths()
	}
	if chooser := sidebar.powers.chooser; chooser != nil {
		if chosen, own := chooser.ListedFiles(project); own {
			paths = chosen
		}
	}
	if sidebar.hidesDeleted() {
		paths = withoutDeleted(model, paths)
	}
	return paths
}

// keepFilter remembers a filter whose trees are kept, forgetting the oldest past keptFilters.
func (sidebar *Sidebar) keepFilter(filter string) {
	if slices.Contains(sidebar.filters, filter) {
		return
	}
	sidebar.filters = append(sidebar.filters, filter)
	if len(sidebar.filters) <= keptFilters {
		return
	}
	oldest := sidebar.filters[0]
	sidebar.filters = slices.Delete(sidebar.filters, 0, 1)
	for key := range sidebar.trees {
		if key.filter == oldest {
			delete(sidebar.trees, key)
		}
	}
}
