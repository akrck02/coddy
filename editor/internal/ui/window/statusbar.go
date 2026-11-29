package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/statusbar"
	ui "github.com/akrck02/go-ui"
)

// buildStatusBar says where the development stands, with the facts of this frame.
func (application *Window) buildStatusBar(context *ui.Context) {
	facts := statusbar.Facts{Loading: application.workspace.Reading(), ChangedFiles: len(application.changedOrder),
		ChangedProjects: application.projectsWithChanges(), Projects: len(application.workspace.Projects),
		CommitsOnly: !application.workspace.WorkingTree, ReadOnly: application.settings.ReadOnly}
	facts.Progress.Done, facts.Progress.Total, facts.Progress.Words = application.progress()
	if application.viewer.IsOpen() {
		facts.Branch = application.openBranch()
	}
	application.statusBar.Build(context, application.appearance.Look(), facts, application.serversPanel.BuildButton)
}

// openBranch is where the open file's branch stands against its base, as the project is now; none
// for a plain folder.
func (application *Window) openBranch() statusbar.Branch {
	project := application.viewer.Project
	for _, current := range application.workspace.Projects {
		if current.Path == project.Path {
			project = current
		}
	}
	if project.Base == "" || project.IsPlainFolder() {
		return statusbar.Branch{} // a plain folder has no branch
	}
	return statusbar.Branch{Name: project.Branch, Base: project.Base, Ahead: project.Ahead}
}

// progress is how far the mode on has gone in its work, for the status bar, and its words. It is
// counted again only when the sidebar's rows are made again, as only then can it change.
func (application *Window) progress() (done, total int, words string) {
	counted := application.counted.Of(progressKey{application.sidebar.Rebuilds(), application.mode}, func(progressKey) progressCount {
		var counted progressCount
		if application.powers.progress != nil {
			counted.done, counted.total = application.powers.progress.Progress()
		}
		if header := application.powers.header; header != nil && counted.total > 0 {
			counted.words = header.Header()
		}
		return counted
	})
	return counted.done, counted.total, counted.words
}

// progressKey is when the mode's progress was counted: at which rows, in which mode.
type progressKey struct {
	rebuilds int
	mode     mode.Mode
}

// progressCount is the mode's progress as it was counted last.
type progressCount struct {
	done, total int
	words       string
}
