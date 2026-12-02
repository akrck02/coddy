package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
)

// shownProject is the project shown: the one of the file open, or of the row selected; nil for none.
func (application *Window) shownProject() *project.Project {
	projects := application.workspace.Projects
	if application.viewer.IsOpen() && application.viewer.Project != nil {
		return application.viewer.Project
	}
	if row, selected := application.sidebar.SelectedRow(); selected && row.Project >= 0 && row.Project < len(projects) {
		return projects[row.Project]
	}
	return nil
}

// ReviewedProject is the project a pull request is chosen for: the one shown, or the first; nil
// with none open.
func (application *Window) ReviewedProject() *project.Project {
	if shown := application.shownProject(); shown != nil {
		return shown
	}
	if len(application.workspace.Projects) > 0 {
		return application.workspace.Projects[0]
	}
	return nil
}

// Review compares a project's head against base, keeps a pull request's comments for the viewer,
// and turns on the first mode that shows the changes.
func (application *Window) Review(path, head, base string, comments map[string]map[int]string) {
	application.workspace.SetReview(path, head, base, comments)
	if index := application.workspace.ProjectIndex(path); index >= 0 {
		application.reload(index)
	}
	application.projectsChanged()
	for _, each := range application.modes {
		if each.ShowsChanges() {
			application.setMode(each)
			break
		}
	}
	application.viewer.Comments = application.commentsOf(application.viewer.Project, application.viewer.Reference.Path)
}

// commentsOf are the comments on a file of a project, when a pull request of it is reviewed.
func (application *Window) commentsOf(project *project.Project, file string) map[int]string {
	if project == nil {
		return nil
	}
	return application.workspace.ReviewComments(project.Path, file)
}
