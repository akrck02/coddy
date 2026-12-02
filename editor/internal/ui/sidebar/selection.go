package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// RevealFile opens the folders around a file and selects it.
func (sidebar *Sidebar) RevealFile(window Window, reference workspace.FileReference) {
	project := sidebar.models.Workspace.Projects[reference.Project]
	if sidebar.Entered != "" && sidebar.Entered != project.Path {
		sidebar.Entered = "" // a file of another project: back to every project to show it
	}
	_, changed := project.ChangeOf(reference.Path)
	if !changed && sidebar.listed.onlyChanged {
		sidebar.models.Projects.ShowEveryProject()
	}
	if sidebar.listed.listing.ChangesOnly() && !changed {
		window.ListEveryFile()
	}
	sidebar.listed.expandTo(reference.Project, reference.Path)
	sidebar.Rebuild()
	sidebar.selectRow(FileRow, reference.Project, reference.Path)
}

// RevealFolder opens a project's folders down to one and selects its row (a lone-folder chain's,
// or the project's for "").
func (sidebar *Sidebar) RevealFolder(window Window, project int, folder string) {
	if project < 0 || project >= len(sidebar.models.Workspace.Projects) {
		return
	}
	if sidebar.Entered != "" && sidebar.Entered != sidebar.models.Workspace.Projects[project].Path {
		sidebar.Entered = ""
	}
	row := sidebar.listed.expandTo(project, folder)
	kind := FolderRow
	if row == "" {
		kind = ProjectRow
	}
	sidebar.Rebuild()
	if sidebar.selectRow(kind, project, row) {
		return
	}
	if sidebar.listed.onlyChanged { // a folder with no change, hidden by the filters
		sidebar.models.Projects.ShowEveryProject()
	}
	if sidebar.listed.listing.ChangesOnly() {
		window.ListEveryFile()
	}
	sidebar.Rebuild()
	sidebar.selectRow(kind, project, row)
}

// selectRow selects and reveals the row of a kind, project and path, and tells whether there was one.
func (sidebar *Sidebar) selectRow(kind RowKind, project int, path string) bool {
	return sidebar.selectFirst(func(row Row) bool {
		return row.Kind == kind && row.Project == project && (kind == ProjectRow || row.Path == path)
	})
}

// selectFirst selects and reveals the first row found, and tells whether there was one.
func (sidebar *Sidebar) selectFirst(found func(row Row) bool) bool {
	for index, row := range sidebar.Rows {
		if found(row) {
			sidebar.Selected = index
			sidebar.list.Reveal(index)
			return true
		}
	}
	return false
}

// activate does what Enter or a click does on a row: open a file, or toggle and show a folder.
func (sidebar *Sidebar) activate(window Window, index int) {
	if index < 0 || index >= len(sidebar.Rows) {
		return
	}
	row := sidebar.Rows[index]
	switch row.Kind {
	case FileRow:
		window.OpenFile(workspace.FileReference{Project: row.Project, Path: row.Path})
	case ProjectRow, FolderRow:
		sidebar.SetExpanded(row, !row.Expanded)
		window.ExploreFolder(row.Project, folderPath(row))
	case NoteRow:
		if row.Project < 0 {
			sidebar.models.Projects.ShowEveryProject()
		}
	}
}

// MoveSelection moves the selection by rows, down for more than 0, stopping at the ends.
func (sidebar *Sidebar) MoveSelection(window Window, rows int) {
	sidebar.Selected += rows
	sidebar.selectionMoved(window)
}

// SelectRow selects a row by its place in Rows, kept within them.
func (sidebar *Sidebar) SelectRow(window Window, index int) {
	sidebar.Selected = index
	sidebar.selectionMoved(window)
}

// PageRows is how many rows the sidebar shows at once, which a page key moves by.
func (sidebar *Sidebar) PageRows() int { return sidebar.list.PageRows() }

// ExpandSelected opens the selected project or folder, or selects its first row when it is open.
func (sidebar *Sidebar) ExpandSelected(window Window) {
	sidebar.expandOrStepIn()
	sidebar.selectionMoved(window)
}

// CollapseSelected closes the selected project or folder, or selects the row holding it when it is
// closed or a file.
func (sidebar *Sidebar) CollapseSelected(window Window) {
	sidebar.collapseOrStepOut()
	sidebar.selectionMoved(window)
}

// OpenSelected enters a project, opens a folder or shows a file, moving the keyboard to it when asked.
func (sidebar *Sidebar) OpenSelected(window Window, moveToFile bool) {
	if sidebar.Rows[sidebar.Selected].Kind == ProjectRow && moveToFile {
		sidebar.Enter(window, sidebar.Rows[sidebar.Selected].Project)
		return
	}
	sidebar.activate(window, sidebar.Selected)
	if sidebar.Selected < len(sidebar.Rows) && sidebar.Rows[sidebar.Selected].Kind == FileRow && moveToFile {
		sidebar.models.Keyboard.Focus = pane.ViewerFocus
	}
	sidebar.selectionMoved(window)
}

// selectionMoved keeps the selection on a row, in sight, and shows the file it is on.
func (sidebar *Sidebar) selectionMoved(window Window) {
	sidebar.Selected = min(max(sidebar.Selected, 0), len(sidebar.Rows)-1)
	sidebar.list.Reveal(sidebar.Selected)
	if sidebar.Stale {
		return
	}
	row := sidebar.Rows[sidebar.Selected] // shown as the selection moves, as a preview
	switch row.Kind {
	case FileRow:
		window.OpenFile(workspace.FileReference{Project: row.Project, Path: row.Path})
	case ProjectRow, FolderRow:
		window.ExploreFolder(row.Project, folderPath(row))
	}
}

// folderPath is the path of a project's or a folder's row in its project, "" for a project.
func folderPath(row Row) string {
	if row.Kind == ProjectRow {
		return ""
	}
	return row.Path
}

// SelectedRow is the row selected, if any.
func (sidebar *Sidebar) SelectedRow() (Row, bool) {
	if sidebar.Selected < 0 || sidebar.Selected >= len(sidebar.Rows) {
		return Row{}, false
	}
	return sidebar.Rows[sidebar.Selected], true
}

// expandOrStepIn opens the selected project or folder, or steps to its first row when it is open.
// It is not Enter, which lists a project alone.
func (sidebar *Sidebar) expandOrStepIn() {
	row := sidebar.Rows[sidebar.Selected]
	if row.Kind != ProjectRow && row.Kind != FolderRow {
		return
	}
	if !row.Expanded {
		sidebar.SetExpanded(row, true)
		return
	}
	if sidebar.Selected+1 < len(sidebar.Rows) {
		sidebar.Selected++
	}
}

// collapseOrStepOut closes the selected project or folder, or steps out to the row holding it. It
// is not Leave, which lists every project again.
func (sidebar *Sidebar) collapseOrStepOut() {
	row := sidebar.Rows[sidebar.Selected]
	if (row.Kind == ProjectRow || row.Kind == FolderRow) && row.Expanded {
		sidebar.SetExpanded(row, false)
		return
	}
	for index := sidebar.Selected - 1; index >= 0; index-- {
		if sidebar.Rows[index].Depth < row.Depth && sidebar.Rows[index].Kind != NoteRow {
			sidebar.Selected = index
			return
		}
	}
}
