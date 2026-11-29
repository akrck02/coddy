package sidebar

import (
	"path/filepath"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/tree"
)

// expansionKey is a project's or folder's place in a mode's listing, opened or closed by hand.
type expansionKey struct {
	listing     string
	changesOnly bool
	project     int
	path        string
}

// expandedKey is a project's or folder's expansion key in the listing on now.
func (sidebar *Sidebar) expandedKey(project int, path string) expansionKey {
	return expansionKey{sidebar.listing.Name(), sidebar.listing.ChangesOnly(), project, path}
}

// isExpanded tells whether a project or folder is open, by the filter, the hand or the default.
func (sidebar *Sidebar) isExpanded(window Window, project int, path string, isProject bool) bool {
	if sidebar.filtersFiles(window, project) {
		return true // the files found: all in sight
	}
	if open, chosen := sidebar.expanded[sidebar.expandedKey(project, path)]; chosen {
		return open
	}
	if sidebar.powers.chooser != nil || sidebar.listing.ChangesOnly() {
		return true // a few files, chosen: all in sight
	}
	return isProject && (len(sidebar.models.Workspace.Projects) == 1 || sidebar.nesting[sidebar.models.Workspace.Projects[project].Path])
}

// Enter takes the sidebar into a project, so only its tree is listed.
func (sidebar *Sidebar) Enter(window Window, project int) {
	if project < 0 || project >= len(sidebar.models.Workspace.Projects) {
		return
	}
	sidebar.Entered = sidebar.models.Workspace.Projects[project].Path
	sidebar.Selected = 0
	sidebar.list.Offset = 0
	sidebar.Rebuild(window)
	if file, open := window.OpenedFile(); open && file.Project == project {
		sidebar.RevealFile(window, file)
	}
}

// Leave goes back to every project, with the one left selected.
func (sidebar *Sidebar) Leave(window Window) {
	left := sidebar.models.Workspace.ProjectIndex(sidebar.Entered)
	sidebar.Entered = ""
	sidebar.Rebuild(window)
	for index, row := range sidebar.Rows {
		if row.Kind == ProjectRow && row.Project == left {
			sidebar.Selected = index
			sidebar.list.Reveal(index)
			return
		}
	}
}

// SetExpanded opens or closes a project or a folder.
func (sidebar *Sidebar) SetExpanded(row Row, open bool) {
	sidebar.setOpen(row.Project, row.Path, open)
	sidebar.Stale = true
}

// setOpen keeps a project or folder open or closed by hand in the listing on now.
func (sidebar *Sidebar) setOpen(project int, path string, open bool) {
	sidebar.expanded[sidebar.expandedKey(project, path)] = open
}

// expandTo opens a project's folders around a path and returns the deepest folder row holding it;
// a chain of lone folders is one row, and a plain folder nesting the project opens first.
func (sidebar *Sidebar) expandTo(window Window, project int, path string) string {
	sidebar.findNesting(window)
	if model := sidebar.models.Workspace.Projects[project]; sidebar.nesting[model.Root] {
		root := sidebar.models.Workspace.ProjectIndex(model.Root)
		place, _ := filepath.Rel(model.Root, model.Path) // a project nested is inside its root
		sidebar.expandTo(window, root, filepath.ToSlash(place))
	}
	sidebar.setOpen(project, "", true)
	folder, row := sidebar.tree(window, project), ""
	for strings.HasPrefix(path, row+"/") || row == "" {
		var inside *tree.Folder
		for _, child := range folder.Folders {
			if child.Path == path || strings.HasPrefix(path, child.Path+"/") || strings.HasPrefix(child.Path, path+"/") {
				inside = child
				break
			}
		}
		if inside == nil {
			break
		}
		sidebar.setOpen(project, inside.Path, true)
		folder, row = inside, inside.Path
	}
	return row
}

// setAllOpen opens or folds every project, or, inside a project, every folder of its tree.
func (sidebar *Sidebar) setAllOpen(window Window, open bool) {
	sidebar.Stale = true
	if project := sidebar.models.Workspace.ProjectIndex(sidebar.Entered); sidebar.Entered != "" && project >= 0 {
		sidebar.setFoldersOpen(project, sidebar.tree(window, project).Folders, open)
		return
	}
	for index := range sidebar.models.Workspace.Projects {
		sidebar.setOpen(index, "", open)
	}
}

// setFoldersOpen opens or folds folders and every folder inside them.
func (sidebar *Sidebar) setFoldersOpen(project int, folders []*tree.Folder, open bool) {
	for _, folder := range folders {
		sidebar.setOpen(project, folder.Path, open)
		sidebar.setFoldersOpen(project, folder.Folders, open)
	}
}
