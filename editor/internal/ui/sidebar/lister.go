package sidebar

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar/wordfilter"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// lister is what the sidebar lists of a workspace: the listing on and its powers, the filters, the
// projects' trees and the folders opened by hand, worked out into rows. It knows nothing of how the
// rows are painted or chosen.
type lister struct {
	workspace *workspace.Workspace
	// projects tells which projects are in sight
	projects pane.Projects
	listing  Listing
	powers   listingPowers
	// layouts are the project layouts tried in order, such as language/jvm's; none fits means plain
	layouts []tree.Layout
	// filter lists only paths holding each of its words, any case
	filter string
	// onlyChanged lists only changed files in a listing of every file, and hides projects with none
	onlyChanged bool
	// expanded keeps what was opened or closed by hand; the rest is open only when changes alone are listed
	expanded map[expansionKey]bool
	trees    treeCache
	// nesting are the plain folders whose trees hold the projects found in them
	nesting map[string]bool
}

// listingPowers are what a listing can do besides listing, nil when it cannot, found once per listing.
type listingPowers struct {
	headed  Headed
	presser Presser
	hider   DeletedHider
	chooser Chooser
}

// set makes a listing the one rows are listed by, finding its powers once.
func (listed *lister) set(listing Listing) {
	listed.listing = listing
	listed.powers = listingPowers{}
	listed.powers.headed, _ = listing.(Headed)
	listed.powers.presser, _ = listing.(Presser)
	listed.powers.hider, _ = listing.(DeletedHider)
	listed.powers.chooser, _ = listing.(Chooser)
}

// changesOnly tells whether only changed files are listed: always in a changes listing, else when asked.
func (listed *lister) changesOnly() bool {
	return listed.listing.ChangesOnly() || listed.onlyChanged
}

// hidesDeleted tells whether the listing leaves out the files the development deleted.
func (listed *lister) hidesDeleted() bool {
	hider := listed.powers.hider
	return hider != nil && hider.HidesDeleted()
}

// decorate is what the listing adds to a row, without git's status when it is not shown.
func (listed *lister) decorate(row Row, showsStatus bool) Decoration {
	decoration := listed.listing.Decorate(row)
	if showsStatus {
		return decoration
	}
	return decoration.withoutStatus()
}

// decorations are what the listing adds to each row, after decorations[:0].
func (listed *lister) decorations(rows []Row, showsStatus bool, decorations []Decoration) []Decoration {
	decorations = decorations[:0]
	for _, row := range rows {
		decorations = append(decorations, listed.decorate(row, showsStatus))
	}
	return decorations
}

// rows lists the projects, or the content of the project entered alone, after rows[:0]; the
// window says which projects it hides.
func (listed *lister) rows(window Window, entered string, rows []Row) []Row {
	listed.findNesting(window)
	rows = rows[:0]
	if entered == "" {
		return listed.addEveryProject(window, rows)
	}
	for index, project := range listed.workspace.Projects {
		if project.Path == entered {
			rows = listed.addProjectContent(rows, index, project, 0)
		}
	}
	return rows
}

// addEveryProject lists each project not hidden, with its content when expanded, and the hidden count.
func (listed *lister) addEveryProject(window Window, rows []Row) []Row {
	hidden := 0
	for _, index := range listed.projectOrder() {
		project := listed.workspace.Projects[index]
		if count, chosen := listed.chosenCount(index); chosen {
			if count == 0 {
				continue // the listing chooses no file of it: not hidden, only not part of it
			}
		} else if listed.projects.Hidden(project) {
			hidden++
			continue
		}
		if !listed.listedByFilter(index) || listed.nesting[project.Root] {
			continue // a project nested in a plain folder is listed in its tree
		}
		if project.IsPlainFolder() && (listed.changesOnly() || listed.powers.chooser != nil) {
			continue // a plain folder has no change to list
		}
		rows = listed.addProject(rows, index, 0)
	}
	if hidden > 0 {
		rows = append(rows, Row{Kind: NoteRow, Project: -1, Quiet: true,
			Label: fmt.Sprintf("%d projects without changes hidden (h shows them)", hidden)})
	}
	return rows
}

// addProject lists a project's row at a depth, and its content when expanded.
func (listed *lister) addProject(rows []Row, index int, depth int) []Row {
	project := listed.workspace.Projects[index]
	expanded := listed.isExpanded(index, "", true)
	rows = append(rows, Row{
		Kind: ProjectRow, Project: index, Label: project.Name, Depth: depth, Expanded: expanded,
		Changed: len(project.Changes), Quiet: project.Loaded && len(project.Changes) == 0 && !project.IsPlainFolder(),
	})
	if expanded {
		rows = listed.addProjectContent(rows, index, project, depth+1)
	}
	return rows
}

// projectOrder is the order the projects are listed in: the listing's, when it chooses its files.
func (listed *lister) projectOrder() []int {
	if chooser := listed.powers.chooser; chooser != nil {
		if order := chooser.ProjectOrder(); order != nil {
			return order
		}
	}
	order := make([]int, len(listed.workspace.Projects))
	for index := range order {
		order[index] = index
	}
	return order
}

// chosenCount is how many files of a project the listing chooses, when it chooses them.
func (listed *lister) chosenCount(project int) (int, bool) {
	chooser := listed.powers.chooser
	if chooser == nil {
		return 0, false
	}
	paths, own := chooser.ListedFiles(project)
	return len(paths), own
}

// addProjectContent lists a project's tree at a depth, or why it cannot be listed yet.
func (listed *lister) addProjectContent(rows []Row, index int, project *project.Project, depth int) []Row {
	if !project.Loaded {
		return append(rows, Row{Kind: NoteRow, Project: index, Label: "Reading…", Depth: depth, Quiet: true})
	}
	if project.Error != nil {
		rows = append(rows, Row{Kind: NoteRow, Project: index, Label: project.Error.Error(), Depth: depth, Quiet: true})
	}
	return listed.addFolder(rows, index, listed.tree(index), depth)
}

// addFolder lists a folder's folders, each with its content when expanded, then its files.
func (listed *lister) addFolder(rows []Row, project int, folder *tree.Folder, depth int) []Row {
	model := listed.workspace.Projects[project]
	for _, child := range folder.Folders {
		if child.IsProject {
			if nested := listed.nestedAt(model, child.Path); nested >= 0 {
				rows = listed.addProject(rows, nested, depth)
			}
			continue
		}
		expanded := listed.isExpanded(project, child.Path, false)
		rows = append(rows, Row{
			Kind: FolderRow, Project: project, Path: child.Path, Label: child.Name, Depth: depth,
			Expanded: expanded, Changed: child.Changed, Role: child.Role,
		})
		if expanded {
			rows = listed.addFolder(rows, project, child, depth+1)
		}
	}
	for _, path := range folder.Files {
		change, _ := model.ChangeOf(path)
		rows = append(rows, Row{
			Kind: FileRow, Project: project, Path: path, Label: tree.BaseName(path), Depth: depth, Status: change.Status,
		})
	}
	return rows
}

// withoutDeleted are the paths the development did not delete, in a new slice.
func withoutDeleted(project *project.Project, paths []string) []string {
	kept := make([]string, 0, len(paths))
	for _, path := range paths {
		if change, changed := project.ChangeOf(path); changed && change.Status == versioncontrol.Deleted {
			continue
		}
		kept = append(kept, path)
	}
	return kept
}

// filtersFiles tells whether the filter picks a project's files: not when empty or naming the project.
func (listed *lister) filtersFiles(project int) bool {
	return listed.filter != "" && !wordfilter.Matches(listed.filter, listed.workspace.Projects[project].Name)
}

// listedByFilter tells whether the filter lets a project be listed: by its name, or by a file of it.
func (listed *lister) listedByFilter(project int) bool {
	if !listed.filtersFiles(project) {
		return true
	}
	folder := listed.tree(project)
	return len(folder.Folders)+len(folder.Files) > 0
}

// expansionKey is a project's or folder's place in a listing, opened or closed by hand.
type expansionKey struct {
	listing     string
	changesOnly bool
	project     int
	path        string
}

// key is a project's or folder's expansion key in the listing on now.
func (listed *lister) key(project int, path string) expansionKey {
	return expansionKey{listed.listing.Name(), listed.listing.ChangesOnly(), project, path}
}

// isExpanded tells whether a project or folder is open, by the filter, the hand or the default.
func (listed *lister) isExpanded(project int, path string, isProject bool) bool {
	if listed.filtersFiles(project) {
		return true // the files found: all in sight
	}
	if open, chosen := listed.expanded[listed.key(project, path)]; chosen {
		return open
	}
	if listed.powers.chooser != nil || listed.listing.ChangesOnly() {
		return true // a few files, chosen: all in sight
	}
	return isProject && (len(listed.workspace.Projects) == 1 || listed.nesting[listed.workspace.Projects[project].Path])
}

// setOpen keeps a project or folder open or closed by hand in the listing on now.
func (listed *lister) setOpen(project int, path string, open bool) {
	listed.expanded[listed.key(project, path)] = open
}

// expandTo opens a project's folders around a path and returns the deepest folder row holding it;
// a chain of lone folders is one row, and a plain folder nesting the project opens first.
func (listed *lister) expandTo(window Window, project int, path string) string {
	listed.findNesting(window)
	if model := listed.workspace.Projects[project]; listed.nesting[model.Root] {
		root := listed.workspace.ProjectIndex(model.Root)
		place, _ := filepath.Rel(model.Root, model.Path) // a project nested is inside its root
		listed.expandTo(window, root, filepath.ToSlash(place))
	}
	listed.setOpen(project, "", true)
	folder, row := listed.tree(project), ""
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
		listed.setOpen(project, inside.Path, true)
		folder, row = inside, inside.Path
	}
	return row
}

// setAllOpen opens or folds every project, or, inside the project entered, every folder of its tree.
func (listed *lister) setAllOpen(entered string, open bool) {
	if project := listed.workspace.ProjectIndex(entered); entered != "" && project >= 0 {
		listed.setFoldersOpen(project, listed.tree(project).Folders, open)
		return
	}
	for index := range listed.workspace.Projects {
		listed.setOpen(index, "", open)
	}
}

// setFoldersOpen opens or folds folders and every folder inside them.
func (listed *lister) setFoldersOpen(project int, folders []*tree.Folder, open bool) {
	for _, folder := range folders {
		listed.setOpen(project, folder.Path, open)
		listed.setFoldersOpen(project, folder.Folders, open)
	}
}
