package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// OpenFile opens a file in the viewer, read on another goroutine, once unsaved edits are safe.
func (application *Window) OpenFile(reference workspace.FileReference) {
	if reference.Project < 0 || reference.Project >= len(application.workspace.Projects) {
		return
	}
	if application.viewer.Editing.Unsaved() && reference != application.viewer.Reference {
		application.edits.keep(func() { application.OpenFile(reference) })
		return
	}
	project := application.workspace.Projects[reference.Project]
	application.folder.Shown = false
	application.viewer.Start(reference, project)
	application.viewer.Uses = application.powers.usesOfFile(reference)
	application.viewer.Comments = commentsOf(&application.workspace, project, reference.Path)
	if document, cached := application.workspace.Document(reference); cached {
		application.viewer.Show(document, application.mode.ShowsChanges())
		return
	}
	workingTree := application.workspace.WorkingTree
	request := application.viewer.Request
	application.work.Run("", func(context.Context) func() {
		read := workspace.ReadDocument(project, reference, workingTree)
		return func() {
			application.workspace.Documents.Keep(read)
			if application.viewer.Request == request {
				application.viewer.Show(read.Document, application.mode.ShowsChanges())
			}
		}
	})
}

// OpenFileAt opens a file and shows one of its lines, marked; 0 shows its top (or first change).
func (application *Window) OpenFileAt(reference workspace.FileReference, line int) {
	application.viewer.GoTo = line
	application.OpenFile(reference)
	view := &application.viewer
	if view.GoTo > 0 && view.Document != nil && view.Reference == reference {
		view.RevealLine(view.GoTo)
	}
}

// stepChangedFile opens the next (or previous) changed file of the whole development.
func (application *Window) stepChangedFile(step int) {
	kept := func(reference workspace.FileReference) bool {
		return application.projects.Shows(reference) && !application.sidebar.LeavesOut(application.workspace.Projects[reference.Project], reference.Path)
	}
	next, found := application.projects.files.nextChanged(application.viewer.Reference, application.viewer.IsOpen(), step, kept)
	if !found {
		return
	}
	application.OpenFile(next)
	application.sidebar.RevealFile(application, next)
}

// openByLabel opens a file named as "project/path/in/it", once the projects have been read.
func (application *Window) openByLabel(label string) {
	reference, found := application.projects.files.byLabel(label)
	if !found {
		application.toast.Say("No file " + label + " in the projects open")
		return
	}
	application.OpenFile(reference)
	application.sidebar.RevealFile(application, reference)
	application.keyboard.Focus = pane.ViewerFocus
}
