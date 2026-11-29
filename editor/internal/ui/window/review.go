package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
)

// ReviewedProject is the project a pull request is chosen for: the one of the file open, or of the
// row selected, or the first; nil with none open.
func (application *Window) ReviewedProject() *project.Project {
	projects := application.workspace.Projects
	switch row, selected := application.sidebar.SelectedRow(); {
	case application.viewer.IsOpen() && application.viewer.Project != nil:
		return application.viewer.Project
	case selected && row.Project >= 0 && row.Project < len(projects):
		return projects[row.Project]
	case len(projects) > 0:
		return projects[0]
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
