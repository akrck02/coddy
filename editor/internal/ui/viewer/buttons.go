package viewer

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// BuildButtons are the ways to show the file open: its language, Markdown formatted or not, and
// while reviewing a changed file, its changes' controls.
func (view *Viewer) BuildButtons(context *ui.Context, window Window, compact, reviewing bool) {
	document := view.Document
	if document == nil {
		return
	}
	if !compact {
		context.Text(document.Language, ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkQuiet})
	}
	if view.formatted.markdown && !document.Binary {
		view.buildFormatSwitch(context)
	}
	if reviewing && document.Changed && !view.Formatted() {
		view.buildViewButtons(context, window, compact)
	}
}

// ButtonsWidth is about how wide BuildButtons is, for the title to leave it room.
func (view *Viewer) ButtonsWidth(context *ui.Context, compact, reviewing bool) float32 {
	document := view.Document
	if document == nil {
		return 0
	}
	width := float32(0)
	if !compact {
		width += context.TextWidth(document.Language, ui.TextStyle{Size: context.Theme.SmallTextSize}) + 12
	}
	if view.formatted.markdown && !document.Binary {
		width += 40
	}
	if reviewing && document.Changed && !view.Formatted() {
		width += 260 // the arrows, the fold, the view and the viewed buttons
	}
	return width
}

// ShowsStatus tells whether the file says how it changed: always in a diff, else as the window says.
func (view *Viewer) ShowsStatus(window Window) bool {
	return view.Mode == DiffView || window.ShowsStatus()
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

// buildViewButtons offers the ways to show a changed file; a narrow view drops the folding's word.
func (view *Viewer) buildViewButtons(context *ui.Context, window Window, compact bool) {
	context.Box(ui.Layout{Width: ui.Fixed(6)}, nil)
	if len(view.Hunks) > 0 {
		buildHunkArrows(context, window)
	}
	if view.Mode != FileView {
		fold, label := window.Binding("toggle-fold"), "Expand"
		fold.Description, fold.Icon = "Show every unchanged line", "unfold-vertical"
		if view.Unfolded() {
			fold.Description, fold.Icon, label = "Fold the unchanged lines", "fold-vertical", "Fold"
		}
		if compact {
			controls.ActionButton(context, fold, false)
		} else {
			controls.LabelledActionButton(context, fold, label)
		}
	}
	view.buildViewSwitch(context, window)
	marker, marks := window.(Marker)
	if !marks {
		return
	}
	if button, shown := marker.FileButton(view.Reference); shown {
		if context.ToolButton(button.Icon, "", button.Tip, button.On) {
			marker.PressFileButton(view.Reference)
		}
	}
}

// buildHunkArrows goes to the previous or the next run of changes, as [ and ] do.
func buildHunkArrows(context *ui.Context, window Window) {
	previous, next := window.Binding("previous-change"), window.Binding("next-change")
	previous.Icon, next.Icon = "chevron-up", "chevron-down"
	controls.ActionButton(context, previous, false)
	controls.ActionButton(context, next, false)
}

// buildViewSwitch switches between the changes, or the uses, and the whole file.
func (view *Viewer) buildViewSwitch(context *ui.Context, window Window) {
	switching := window.Binding("toggle-diff")
	tipped := func(description string) string {
		switching.Description = description
		return switching.Tip()
	}
	other, choice := DiffView, ui.IconTab{Icon: "file-diff", Name: tipped("The changes")}
	if len(view.Uses) > 0 {
		other, choice = UsesView, ui.IconTab{Icon: "file-search", Name: tipped("The uses")}
	}
	chosen := 0
	if view.Mode == FileView {
		chosen = 1
	}
	if context.IconTabs("view mode", &chosen, []ui.IconTab{choice, {Icon: "file-code", Name: tipped("The whole file")}}) {
		if chosen == 1 {
			view.SetMode(FileView)
		} else {
			view.SetMode(other)
		}
	}
}
