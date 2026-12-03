package window

import (
	"errors"

	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/dialogs"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// edits keeps the edits of the file open safe: it saves them, asks before they would be lost
// (then runs once they are safe), and asks when the file changed on disk since it was read.
type edits struct {
	viewer    *viewer.Viewer
	workspace *workspace.Workspace
	toast     *pane.Toast
	// readOnly is the settings' read-only; readOnlyHint the key that turns it off, to say so
	readOnly     *bool
	readOnlyHint func() string
	// refresh reads a project again, by its place; reopen opens a file again, read from disk
	refresh func(project int)
	reopen  func(file workspace.FileReference)

	unsaved, conflict dialogs.Question
	then              func()
}

// asking tells whether a question about the edits is open.
func (kept *edits) asking() bool { return kept.unsaved.Open || kept.conflict.Open }

// keep does what was asked for once the edits of the file open are safe: at once when there are
// none, else after asking to save or discard them.
func (kept *edits) keep(then func()) {
	if !kept.viewer.Editing.Unsaved() {
		then()
		return
	}
	name := workspace.BaseName(kept.viewer.Reference.Path)
	kept.unsaved = dialogs.Question{Open: true, Title: "Save the changes to " + name + "?",
		Caption: "Your changes are lost if you don't save them.", Answers: [2]string{"Save", "Don't save"}}
	kept.then = then
}

// save writes the file being edited, unless it changed on disk since it was read: then it asks.
func (kept *edits) save() bool {
	if kept.viewer.Editing.Buffer == nil || *kept.readOnly {
		return false
	}
	return kept.write(kept.viewer.Editing.EditedFrom())
}

// write saves the file being edited over the file on disk as read describes it, and reads its
// project again so the tree, the counts and the diff show the change.
func (kept *edits) write(read document.Stamp) bool {
	view := kept.viewer
	content := view.Editing.Buffer.Text()
	stamp, err := document.Save(view.Project, view.Reference.Path, content, read)
	if errors.Is(err, document.ChangedOnDisk) {
		kept.conflict = dialogs.Question{Open: true, Title: workspace.BaseName(view.Reference.Path) + " changed on disk",
			Caption: "Someone changed the file since it was read.", Answers: [2]string{"Keep mine", "Take theirs"}}
		return false
	}
	if err != nil {
		kept.toast.Say("Not saved: " + err.Error())
		return false
	}
	view.Editing.Saved(content, stamp)
	if index := kept.workspace.ProjectIndex(view.Project.Path); index >= 0 {
		kept.refresh(index)
	}
	return true
}

// keepMine saves over the file changed on disk, then does what was waiting for the save.
func (kept *edits) keepMine() {
	view := kept.viewer
	if now, err := document.StampOf(view.Project, view.Reference.Path); err == nil && kept.write(now) {
		kept.doWhatWasAsked()
	}
}

// takeTheirs drops the edits and reads the file again from disk, then does what was waiting.
func (kept *edits) takeTheirs() {
	view := kept.viewer
	view.Editing.Buffer = nil
	kept.workspace.Documents.Forget(view.Reference)
	view.Document = nil
	kept.reopen(view.Reference)
	kept.doWhatWasAsked()
}

// doWhatWasAsked runs what was waiting for the edits to be saved or discarded, if anything.
func (kept *edits) doWhatWasAsked() {
	then := kept.then
	kept.then = nil
	if then != nil {
		then()
	}
}

// build shows the question about the edits that is open, if one is, and does what it is answered.
func (kept *edits) build(context *ui.Context) {
	switch kept.unsaved.Build(context) {
	case dialogs.First:
		kept.answerUnsaved(true)
	case dialogs.Second:
		kept.answerUnsaved(false)
	case dialogs.Cancelled:
		kept.then = nil
	}
	switch kept.conflict.Build(context) {
	case dialogs.First:
		kept.keepMine()
	case dialogs.Second:
		kept.takeTheirs()
	case dialogs.Cancelled:
		kept.then = nil
	}
}

// answerUnsaved saves or discards the edits, then does what was asked for. When the file changed
// on disk, that waits for the answer to the next question; when it cannot be saved, it is dropped.
func (kept *edits) answerUnsaved(save bool) {
	switch {
	case !save:
		kept.viewer.Editing.Discard()
		kept.doWhatWasAsked()
	case *kept.readOnly:
		kept.toast.Say("Read-only: turn editing on (" + kept.readOnlyHint() + ") to save")
		kept.then = nil
	case kept.save():
		kept.doWhatWasAsked()
	case !kept.conflict.Open:
		kept.then = nil
	}
}
