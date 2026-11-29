package window

import (
	"errors"

	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
	platform "github.com/akrck02/go-ui/window"
)

// questions are the two dialogs about edits: unsaved edits that would be lost (then runs once
// they are safe), and a file changed on disk since it was read.
type questions struct {
	unsavedOpen  bool
	then         func()
	conflictOpen bool
}

// Unsaved tells whether a file has edits not saved: only the file open can.
func (application *Window) Unsaved(file workspace.FileReference) bool {
	return application.viewer.Unsaved() && application.viewer.Reference == file
}

// keepingEdits does what was asked for once the edits of the file open are safe: at once when
// there are none, else after asking to save or discard them.
func (application *Window) keepingEdits(then func()) {
	if !application.viewer.Unsaved() {
		then()
		return
	}
	application.questions.unsavedOpen, application.questions.then = true, then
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
	if view.Edit == nil || application.settings.ReadOnly {
		return false
	}
	return application.write(view.EditedFrom())
}

// write saves the file being edited over the file on disk as read describes it, and reads its
// project again so the tree, the counts and the diff show the change.
func (application *Window) write(read document.Stamp) bool {
	view := &application.viewer
	content := view.Edit.Text()
	stamp, err := document.Save(view.Project, view.Reference.Path, content, read)
	if errors.Is(err, document.ChangedOnDisk) {
		application.questions.conflictOpen = true
		return false
	}
	if err != nil {
		application.toast.Say("Not saved: " + err.Error())
		return false
	}
	view.Saved(content, stamp)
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
	view.Edit = nil
	application.workspace.Forget(view.Reference)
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

// buildQuestions shows the dialog about edits that is open, if one is.
func (application *Window) buildQuestions(context *ui.Context) {
	asked := &application.questions
	name := workspace.BaseName(application.viewer.Reference.Path)
	if asked.unsavedOpen {
		application.ask(context, "Save the changes to "+name+"?", "Your changes are lost if you don't save them.",
			[2]string{"Save", "Don't save"}, &asked.unsavedOpen, application.answerUnsaved)
	}
	if asked.conflictOpen {
		application.ask(context, name+" changed on disk", "Someone changed the file since it was read.",
			[2]string{"Keep mine", "Take theirs"}, &asked.conflictOpen, func(first bool) {
				if first {
					application.keepMine()
				} else {
					application.takeTheirs()
				}
			})
	}
}

// answerUnsaved saves or discards the edits, then does what was asked for. When the file changed
// on disk, that waits for the answer to the next question; when it cannot be saved, it is dropped.
func (application *Window) answerUnsaved(save bool) {
	switch {
	case !save:
		application.viewer.Discard()
		application.doWhatWasAsked()
	case application.settings.ReadOnly:
		application.toast.Say("Read-only: turn editing on (" + application.Binding("read-only").Hint() + ") to save")
		application.questions.then = nil
	case application.save():
		application.doWhatWasAsked()
	case !application.questions.conflictOpen:
		application.questions.then = nil
	}
}

// ask shows a question with two answers and Cancel; answer hears whether the first was chosen.
func (application *Window) ask(context *ui.Context, title, caption string, answers [2]string, open *bool, answer func(first bool)) {
	chosen := 0
	dismissed := context.Sheet(title, ui.SheetOptions{}, func() {
		context.Caption(caption)
		context.Row(func() {
			context.Spacer()
			if context.Button("Cancel") {
				*open = false
				application.questions.then = nil
			}
			if context.Button(answers[1]) {
				chosen = 2
			}
			if context.PrimaryButton(answers[0]) {
				chosen = 1
			}
		})
	})
	if dismissed {
		*open = false
		application.questions.then = nil
	}
	if chosen > 0 {
		*open = false
		answer(chosen == 1)
	}
}

func workingTreeNote(on bool) string {
	if on {
		return "Counting the changes not committed yet"
	}
	return "Comparing the last commit only"
}

// leavingFor runs going once unsaved edits are kept or dropped; a cancel does nothing.
func (application *Window) leavingFor(reference workspace.FileReference, going func()) {
	if application.viewer.Reference != reference {
		application.keepingEdits(going)
		return
	}
	going()
}
