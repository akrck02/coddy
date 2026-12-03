package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// projectsWithChanges counts the projects the development changed.
func projectsWithChanges(projects []*project.Project) int {
	count := 0
	for _, project := range projects {
		if len(project.Changes) > 0 {
			count++
		}
	}
	return count
}

// enterCurrentProject takes the sidebar into the project of the selected row, or of the file open.
func (application *Window) enterCurrentProject() {
	if row, ok := application.sidebar.SelectedRow(); ok && row.Project >= 0 && application.keyboard.Focus == pane.SidebarFocus {
		application.sidebar.Enter(application, row.Project)
		return
	}
	if application.viewer.IsOpen() {
		application.sidebar.Enter(application, application.viewer.Reference.Project)
	}
}

// ShownProject is the project shown: the one of the file open, or of the row selected; nil for none.
func (application *Window) ShownProject() *project.Project {
	projects := application.workspace.Projects
	if application.viewer.IsOpen() && application.viewer.Project != nil {
		return application.viewer.Project
	}
	if row, selected := application.sidebar.SelectedRow(); selected && row.Project >= 0 && row.Project < len(projects) {
		return projects[row.Project]
	}
	return nil
}

// ShowReview reads a project again, now reviewed, turns on the first mode that shows the changes,
// and gives the viewer the pull request's comments.
func (application *Window) ShowReview(path string) {
	if index := application.workspace.ProjectIndex(path); index >= 0 {
		application.projects.refresh(index)
	}
	application.projects.changed()
	for _, each := range application.modes {
		if each.ShowsChanges() {
			application.setMode(each)
			break
		}
	}
	application.viewer.Comments = commentsOf(&application.workspace, application.viewer.Project, application.viewer.Reference.Path)
}

// commentsOf are the comments on a file of a project, when a pull request of it is reviewed.
func commentsOf(opened *workspace.Workspace, project *project.Project, file string) map[int]string {
	if project == nil {
		return nil
	}
	return opened.ReviewComments(project.Path, file)
}
