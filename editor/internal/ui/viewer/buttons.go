package viewer

import (
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// ShowsStatus tells whether the file says how it changed: always in a diff, else as StatusShown says.
func (view *Viewer) ShowsStatus() bool {
	return view.Mode == DiffView || (view.StatusShown != nil && view.StatusShown())
}

// TakesTyping tells whether the keyboard is in a whole, editable file, with editing on.
func (view *Viewer) TakesTyping() bool {
	keyboard := view.models.Keyboard
	return !keyboard.ReadOnly && keyboard.Focus == pane.ViewerFocus && view.Editable()
}

// buildEmpty is how to start while no file is open, in a workspace of a number of projects.
func buildEmpty(context *ui.Context, window Window, projects int) {
	palette := context.Theme
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), AlignX: ui.Center, AlignY: ui.Center, Gap: 14}, func() {
		context.IconSized("files", 40, palette.InkQuiet.WithAlpha(0.5))
		if projects == 0 {
			context.Text("Open a repository, or a folder of repositories", ui.TextStyle{Color: palette.InkSoft})
			if context.PrimaryIconButton("folder-open", "Open folder") {
				window.OpenFolder()
			}
			return
		}
		context.Box(ui.Layout{Direction: ui.Vertical, Gap: 6}, func() {
			for _, hint := range [][2]string{
				{"Find a file", "⇧⇧"}, {"Next changed file", "⌘⇧N"}, {"Another mode", "⌘⇧0"}, {"Every key", "F1"},
			} {
				context.Box(ui.Layout{Width: ui.Fixed(260), Gap: 12}, func() {
					context.Text(hint[0], ui.TextStyle{Color: palette.InkQuiet})
					context.Spacer()
					context.Text(hint[1], ui.TextStyle{Color: palette.InkSoft, Weight: draw2d.Mono})
				})
			}
		})
	})
}
