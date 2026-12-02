package window

import (
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// Unsaved tells whether a file has edits not saved: only the file open can.
func (application *Window) Unsaved(file workspace.FileReference) bool {
	return application.viewer.Editing.Unsaved() && application.viewer.Reference == file
}

// toggleWorkingTree counts the changes not committed yet, or the commits only; the files are read
// again, from disk or from the last commit.
func (application *Window) toggleWorkingTree() {
	counted := application.workspace.ToggleWorkingTree()
	application.reloadAll()
	application.toast.Say(workingTreeNote(counted))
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
		application.edits.keep(going)
		return
	}
	going()
}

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
	if commandRan || !application.Editing() || application.ModalOpen() || context.WantsKeyboard() {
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

// Editing tells whether the keyboard is in a whole, editable file in the viewer.
func (application *Window) Editing() bool {
	return !application.settings.ReadOnly && application.focus == viewerPane && application.viewer.Editable()
}
