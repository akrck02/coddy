package window

import (
	"errors"

	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/dialogs"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
	platform "github.com/akrck02/go-ui/window"
)

// questions are the two dialogs about edits: unsaved edits that would be lost (then runs once
// they are safe), and a file changed on disk since it was read.
type questions struct {
	unsaved  dialogs.Question
	then     func()
	conflict dialogs.Question
}

// Unsaved tells whether a file has edits not saved: only the file open can.
func (application *Window) Unsaved(file workspace.FileReference) bool {
	return application.viewer.Editing.Unsaved() && application.viewer.Reference == file
}

// keepingEdits does what was asked for once the edits of the file open are safe: at once when
// there are none, else after asking to save or discard them.
func (application *Window) keepingEdits(then func()) {
	if !application.viewer.Editing.Unsaved() {
		then()
		return
	}
	name := workspace.BaseName(application.viewer.Reference.Path)
	application.questions.unsaved = dialogs.Question{Open: true, Title: "Save the changes to " + name + "?",
		Caption: "Your changes are lost if you don't save them.", Answers: [2]string{"Save", "Don't save"}}
	application.questions.then = then
}

// toggleWorkingTree counts the changes not committed yet, or the commits only; the files are read
// again, from disk or from the last commit.
func (application *Window) toggleWorkingTree() {
	counted := application.workspace.ToggleWorkingTree()
	application.reloadAll()
	application.toast.Say(workingTreeNote(counted))
}

// quit closes the window, asking first about edits not saved.
func (application *Window) quit() { application.keepingEdits(platform.Quit) }

// save writes the file being edited, unless it changed on disk since it was read: then it asks.
func (application *Window) save() bool {
	view := &application.viewer
	if view.Editing.Buffer == nil || application.settings.ReadOnly {
		return false
	}
	return application.write(view.Editing.EditedFrom())
}

// write saves the file being edited over the file on disk as read describes it, and reads its
// project again so the tree, the counts and the diff show the change.
func (application *Window) write(read document.Stamp) bool {
	view := &application.viewer
	content := view.Editing.Buffer.Text()
	stamp, err := document.Save(view.Project, view.Reference.Path, content, read)
	if errors.Is(err, document.ChangedOnDisk) {
		application.questions.conflict = dialogs.Question{Open: true, Title: workspace.BaseName(view.Reference.Path) + " changed on disk",
			Caption: "Someone changed the file since it was read.", Answers: [2]string{"Keep mine", "Take theirs"}}
		return false
	}
	if err != nil {
		application.toast.Say("Not saved: " + err.Error())
		return false
	}
	view.Editing.Saved(content, stamp)
	if index := application.workspace.ProjectIndex(view.Project.Path); index >= 0 {
		application.reload(index)
	}
	return true
}

// keepMine saves over the file changed on disk, then does what was waiting for the save.
func (application *Window) keepMine() {
	view := &application.viewer
	if now, err := document.StampOf(view.Project, view.Reference.Path); err == nil && application.write(now) {
		application.doWhatWasAsked()
	}
}

// takeTheirs drops the edits and reads the file again from disk, then does what was waiting.
func (application *Window) takeTheirs() {
	view := &application.viewer
	view.Editing.Buffer = nil
	application.workspace.Documents.Forget(view.Reference)
	view.Document = nil
	application.openFile(view.Reference)
	application.doWhatWasAsked()
}

// doWhatWasAsked runs what was waiting for the edits to be saved or discarded, if anything.
func (application *Window) doWhatWasAsked() {
	then := application.questions.then
	application.questions.then = nil
	if then != nil {
		then()
	}
}

// buildQuestions shows the dialog about edits that is open, if one is, and does what it is answered.
func (application *Window) buildQuestions(context *ui.Context) {
	asked := &application.questions
	switch asked.unsaved.Build(context) {
	case dialogs.First:
		application.answerUnsaved(true)
	case dialogs.Second:
		application.answerUnsaved(false)
	case dialogs.Cancelled:
		asked.then = nil
	}
	switch asked.conflict.Build(context) {
	case dialogs.First:
		application.keepMine()
	case dialogs.Second:
		application.takeTheirs()
	case dialogs.Cancelled:
		asked.then = nil
	}
}

// answerUnsaved saves or discards the edits, then does what was asked for. When the file changed
// on disk, that waits for the answer to the next question; when it cannot be saved, it is dropped.
func (application *Window) answerUnsaved(save bool) {
	switch {
	case !save:
		application.viewer.Editing.Discard()
		application.doWhatWasAsked()
	case application.settings.ReadOnly:
		application.toast.Say("Read-only: turn editing on (" + application.Binding("read-only").Hint() + ") to save")
		application.questions.then = nil
	case application.save():
		application.doWhatWasAsked()
	case !application.questions.conflict.Open:
		application.questions.then = nil
	}
}

func workingTreeNote(on bool) string {
	if on {
		return "Counting the changes not committed yet"
	}
	return "Comparing the last commit only"
}

// LeaveFor runs going once unsaved edits are kept or dropped; a cancel does nothing.
func (application *Window) LeaveFor(reference workspace.FileReference, going func()) {
	if application.viewer.Reference != reference {
		application.keepingEdits(going)
		return
	}
	going()
}

// Editing tells whether the keyboard is in the file being edited.
func (application *Window) Editing() bool { return application.editing() }

// The steps of the command that cuts, copies and pastes, one per key.
const (
	cutting = iota + 1
	copying
	pasting
)

// clipboardEdit cuts or copies the selection to the clipboard, or pastes the clipboard over it.
func (application *Window) clipboardEdit(context *ui.Context, step int) {
	application.viewer.Apply(func(buffer *text.Buffer) {
		switch step {
		case cutting:
			if cut := buffer.Cut(); cut != "" {
				context.Copy(cut)
			}
		case copying:
			if selected := buffer.SelectedText(); selected != "" {
				context.Copy(selected)
			}
		case pasting:
			buffer.Paste(context.ClipboardText())
		}
	})
}

// typeInTheFile gives the frame's keys to the file being edited, when no command took them.
func (application *Window) typeInTheFile(context *ui.Context, commandRan bool) {
	if commandRan || !application.editing() || application.ModalOpen() || context.WantsKeyboard() {
		return
	}
	application.viewer.TypeText(application.keys)
}

// copyPath puts the open file's path, from the project's top, on the clipboard.
func (application *Window) copyPath(context *ui.Context) {
	if !application.viewer.IsOpen() {
		return
	}
	path := application.viewer.Project.Name + "/" + application.viewer.Reference.Path
	context.Copy(path)
	application.toast.Say("Copied " + path)
}

// editing tells whether the keyboard is in a whole, editable file in the viewer.
func (application *Window) editing() bool {
	return !application.settings.ReadOnly && application.focus == viewerPane && application.viewer.Editable()
}
