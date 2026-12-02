package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// RowKind is what a row of the sidebar stands for.
type RowKind int

const (
	ProjectRow RowKind = iota
	FolderRow
	FileRow
	NoteRow // a line of explanation: projects hidden, a project still loading
)

// Row is a row of the sidebar.
type Row struct {
	Kind     RowKind
	Project  int
	Path     string // a folder's or a file's path in the project
	Label    string
	Depth    int
	Expanded bool
	Status   versioncontrol.Status
	Changed  int // changed files inside a project or a folder
	Quiet    bool
	Role     tree.FolderRole
}

// Rebuild lays the projects out as rows, keeping the selected row on the same thing.
func (sidebar *Sidebar) Rebuild(window Window) {
	var previous Row
	hadSelection := sidebar.Selected >= 0 && sidebar.Selected < len(sidebar.Rows)
	if hadSelection {
		previous = sidebar.Rows[sidebar.Selected]
	}
	if sidebar.Entered != "" && sidebar.models.Workspace.ProjectIndex(sidebar.Entered) < 0 {
		sidebar.Entered = "" // the project was closed
	}
	sidebar.Rows = sidebar.listed.rows(window, sidebar.Entered, sidebar.Rows)
	sidebar.Stale = false
	sidebar.list.Count = len(sidebar.Rows)
	sidebar.decorations = sidebar.listed.decorations(sidebar.Rows, sidebar.ShowsStatus(), sidebar.decorations)
	sidebar.decoratedWithoutStatus = !sidebar.ShowsStatus()
	sidebar.serverBadges = serverBadges(sidebar.Rows, sidebar.models.Workspace.Projects, sidebar.serverBadges)
	sidebar.anyOpen = anyExpanded(sidebar.Rows)
	sidebar.header = ""
	if headed := sidebar.listed.powers.headed; headed != nil {
		sidebar.header = headed.Header()
	}
	sidebar.rebuilds++
	if hadSelection {
		for index, row := range sidebar.Rows {
			if row.Kind == previous.Kind && row.Project == previous.Project && row.Path == previous.Path {
				sidebar.Selected = index
				return
			}
		}
	}
	sidebar.Selected = pane.Within(sidebar.Selected, len(sidebar.Rows))
}

// LeavesOut tells whether a changed file is always left out: a deleted one, in a mode that hides them.
func (sidebar *Sidebar) LeavesOut(project *project.Project, path string) bool {
	if !sidebar.listed.hidesDeleted() {
		return false
	}
	change, changed := project.ChangeOf(path)
	return changed && change.Status == versioncontrol.Deleted
}

// serverBadges are each row's badge of the files servers wrote in its project, "" for a row not
// of a project, after badges[:0].
func serverBadges(rows []Row, projects []*project.Project, badges []string) []string {
	badges = badges[:0]
	for _, row := range rows {
		badge := ""
		if row.Kind == ProjectRow {
			badge = serverBadge(projects[row.Project])
		}
		badges = append(badges, badge)
	}
	return badges
}

// anyExpanded tells whether a project or a folder of rows is open.
func anyExpanded(rows []Row) bool {
	for _, row := range rows {
		if (row.Kind == ProjectRow || row.Kind == FolderRow) && row.Expanded {
			return true
		}
	}
	return false
}
