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
	if folder, built := sidebar.trees.folders[key]; built {
		return folder
	}
	isChanged := func(path string) bool { _, changed := model.ChangeOf(path); return changed }
	paths := sidebar.listedPaths(model, project)
	if key.filter != "" {
		paths = sidebar.found(paths)
	}
	var folder *tree.Folder
	if key.nested {
		folder = tree.BuildAround(paths, sidebar.placesIn(window, model), isChanged)
	} else {
		folder = tree.LayoutOf(sidebar.Layouts, model.Files).Tree(paths, isChanged)
	}
	sidebar.trees.keep(key, folder)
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

// treeCache keeps the trees built, by what each depends on, and those of the last keptFilters
// filters typed only: each letter typed is a new filter.
type treeCache struct {
	folders map[treeKey]*tree.Folder
	filters []string // the filters whose trees are kept, oldest first
}

func newTreeCache() treeCache { return treeCache{folders: map[treeKey]*tree.Folder{}} }

// keep keeps a tree built, forgetting those of the oldest filter past keptFilters.
func (cache *treeCache) keep(key treeKey, folder *tree.Folder) {
	cache.folders[key] = folder
	if key.filter == "" || slices.Contains(cache.filters, key.filter) {
		return
	}
	cache.filters = append(cache.filters, key.filter)
	if len(cache.filters) <= keptFilters {
		return
	}
	oldest := cache.filters[0]
	cache.filters = slices.Delete(cache.filters, 0, 1)
	for kept := range cache.folders {
		if kept.filter == oldest {
			delete(cache.folders, kept)
		}
	}
}

// forgetAll forgets every tree, as the projects changed.
func (cache *treeCache) forgetAll() {
	clear(cache.folders)
	cache.filters = cache.filters[:0]
}
