package title

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
)

// BuildButtons are the ways to show the file open in a view: its language, Markdown formatted or not, and
// while reviewing a changed file, its changes' controls.
func BuildButtons(context *ui.Context, window viewer.Window, view *viewer.Viewer, compact, reviewing bool) {
	document := view.Document
	if document == nil {
		return
	}
	if !compact {
		context.Text(document.Language, ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkQuiet})
	}
	if view.Markdown.IsFile() && !document.Binary {
		buildFormatSwitch(context, view)
	}
	if reviewing && document.Changed && !view.Formatted() {
		buildViewButtons(context, window, view, compact)
	}
}

// ButtonsWidth is about how wide BuildButtons is, for the title to leave it room.
func ButtonsWidth(context *ui.Context, view *viewer.Viewer, compact, reviewing bool) float32 {
	document := view.Document
	if document == nil {
		return 0
	}
	width := float32(0)
	if !compact {
		width += context.TextWidth(document.Language, ui.TextStyle{Size: context.Theme.SmallTextSize}) + 12
	}
	if view.Markdown.IsFile() && !document.Binary {
		width += 40
	}
	if reviewing && document.Changed && !view.Formatted() {
		width += 260 // the arrows, the fold, the view and the viewed buttons
	}
	return width
}

// buildViewButtons offers the ways to show a changed file; a narrow view drops the folding's word.
func buildViewButtons(context *ui.Context, window viewer.Window, view *viewer.Viewer, compact bool) {
	context.Box(ui.Layout{Width: ui.Fixed(6)}, nil)
	if len(view.Hunks) > 0 {
		buildHunkArrows(context, window)
	}
	if view.Mode != viewer.FileView {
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
	buildViewSwitch(context, window, view)
	marker, marks := window.(viewer.Marker)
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
func buildHunkArrows(context *ui.Context, window viewer.Window) {
	previous, next := window.Binding("previous-change"), window.Binding("next-change")
	previous.Icon, next.Icon = "chevron-up", "chevron-down"
	controls.ActionButton(context, previous, false)
	controls.ActionButton(context, next, false)
}

// buildViewSwitch switches between the changes, or the uses, and the whole file.
func buildViewSwitch(context *ui.Context, window viewer.Window, view *viewer.Viewer) {
	switching := window.Binding("toggle-diff")
	tipped := func(description string) string {
		switching.Description = description
		return switching.Tip()
	}
	other, choice := viewer.DiffView, ui.IconTab{Icon: "file-diff", Name: tipped("The changes")}
	if len(view.Uses) > 0 {
		other, choice = viewer.UsesView, ui.IconTab{Icon: "file-search", Name: tipped("The uses")}
	}
	chosen := 0
	if view.Mode == viewer.FileView {
		chosen = 1
	}
	if context.IconTabs("view mode", &chosen, []ui.IconTab{choice, {Icon: "file-code", Name: tipped("The whole file")}}) {
		if chosen == 1 {
			view.SetMode(viewer.FileView)
		} else {
			view.SetMode(other)
		}
	}
}

// buildFormatSwitch is the eye: on, the file shows formatted from its top; off, as its text.
func buildFormatSwitch(context *ui.Context, view *viewer.Viewer) {
	tip := "Show it formatted"
	if view.Formatted() {
		tip = "Show its text, to edit it"
	}
	if context.ToolButton("eye", "", tip, view.Formatted()) {
		view.Markdown.Toggle()
		view.List.Offset, view.List.OffsetX = 0, 0
	}
}
