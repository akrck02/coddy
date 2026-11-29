package window

import (
	"github.com/akrck02/coddy/editor/internal/text"
	ui "github.com/akrck02/go-ui"
)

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
	application.viewer.Apply(application, func(buffer *text.Buffer) {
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
	application.viewer.TypeText(application, application.keys)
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
