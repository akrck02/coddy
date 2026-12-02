package sidebar

import (
	"path/filepath"
	"slices"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar/wordfilter"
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
func (listed *lister) tree(project int) *tree.Folder {
	model := listed.workspace.Projects[project]
	key := treeKey{project, listed.listing.Name(), listed.changesOnly(), "", listed.nesting[model.Path]}
	if listed.filtersFiles(project) {
		key.filter = listed.filter
	}
	if folder, built := listed.trees.folders[key]; built {
		return folder
	}
	isChanged := func(path string) bool { _, changed := model.ChangeOf(path); return changed }
	paths := listed.listedPaths(model, project)
	if key.filter != "" {
		paths = wordfilter.Found(listed.filter, paths)
	}
	var folder *tree.Folder
	if key.nested {
		folder = tree.BuildAround(paths, listed.placesIn(model), isChanged)
	} else {
		folder = tree.LayoutOf(listed.layouts, model.Files).Tree(paths, isChanged)
	}
	listed.trees.keep(key, folder)
	return folder
}

// listedPaths are a project's paths the listing shows before any filter, less deleted ones if hidden.
func (listed *lister) listedPaths(model *project.Project, project int) []string {
	paths := model.Files
	if listed.changesOnly() {
		paths = model.ChangedPaths()
	}
	if chooser := listed.powers.chooser; chooser != nil {
		if chosen, own := chooser.ListedFiles(project); own {
			paths = chosen
		}
	}
	if listed.hidesDeleted() {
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

// findNesting finds the plain folders whose trees hold projects found in them; a list of changes,
// chosen files or a filter lists those projects at the top instead, as it is not about places.
func (listed *lister) findNesting(window Window) {
	clear(listed.nesting)
	if listed.powers.chooser != nil || listed.changesOnly() || listed.filter != "" {
		return
	}
	for _, project := range listed.workspace.Projects {
		if project.IsPlainFolder() && !listed.projects.Hidden(project) {
			if listed.nesting == nil {
				listed.nesting = map[string]bool{}
			}
			listed.nesting[project.Path] = true
		}
	}
}

// nestedAt is the window's index of the project nested at a place in a plain folder, or -1.
func (listed *lister) nestedAt(root *project.Project, place string) int {
	path := filepath.Join(root.Path, filepath.FromSlash(place))
	for index, project := range listed.workspace.Projects {
		if project.Root == root.Path && project.Path == path {
			return index
		}
	}
	return -1
}

// placesIn are the paths, inside a plain folder that nests them, of the projects found in it.
func (listed *lister) placesIn(root *project.Project) []string {
	if !listed.nesting[root.Path] {
		return nil
	}
	var places []string
	for _, project := range listed.workspace.Projects {
		if project.Root != root.Path {
			continue
		}
		if relative, err := filepath.Rel(root.Path, project.Path); err == nil {
			places = append(places, filepath.ToSlash(relative))
		}
	}
	return places
}
