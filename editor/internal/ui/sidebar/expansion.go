package sidebar

// Enter takes the sidebar into a project, so only its tree is listed.
func (sidebar *Sidebar) Enter(window Window, project int) {
	if project < 0 || project >= len(sidebar.models.Workspace.Projects) {
		return
	}
	sidebar.Entered = sidebar.models.Workspace.Projects[project].Path
	sidebar.Selected = 0
	sidebar.list.Offset = 0
	sidebar.Rebuild(window)
	if file, open := sidebar.models.Opened.Shown(); open && file.Project == project {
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
	sidebar.listed.setOpen(row.Project, row.Path, open)
	sidebar.Stale = true
}
