package viewer

import (
	"fmt"
	"path"
	"strings"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

func (view *Viewer) buildEmpty(context *ui.Context, window Window) {
	palette := context.Theme
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), AlignX: ui.Center, AlignY: ui.Center, Gap: 14}, func() {
		context.IconSized("files", 40, palette.InkQuiet.WithAlpha(0.5))
		if !window.HasProjects() {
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

// buildChange says how the file changed: its status, the path it came from, the lines added and
// gone.
func (view *Viewer) buildChange(context *ui.Context, compact bool) {
	palette := context.Theme
	change := view.Document.Change
	context.Box(ui.Layout{Width: ui.Fixed(4)}, nil)
	if !compact {
		context.Text(statusName(change.Status), ui.TextStyle{Size: palette.SmallTextSize, Color: controls.StatusColour(palette, change.Status)})
	}
	if change.OldPath != change.Path && !compact {
		context.Text("from "+change.OldPath, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet})
	}
	if view.Added > 0 {
		context.Text(view.added.Of(view.Added, addedWords), ui.TextStyle{Color: palette.Positive, Weight: draw2d.Mono, Size: palette.SmallTextSize})
	}
	if view.Gone > 0 {
		context.Text(view.gone.Of(view.Gone, goneWords), ui.TextStyle{Color: palette.Danger, Weight: draw2d.Mono, Size: palette.SmallTextSize})
	}
}

// buildViewButtons offers the ways to show a changed file: the changes' arrows, folding, the view
// and the mode's button. A narrow view shows the folding's icon without its word.
func (view *Viewer) buildViewButtons(context *ui.Context, window Window, compact bool) {
	context.Box(ui.Layout{Width: ui.Fixed(6)}, nil)
	if len(view.Hunks) > 0 {
		view.buildHunkArrows(context, window)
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
		if controls.ToolButton(context, button.Tip, button.Icon, button.On) {
			marker.PressFileButton(view.Reference)
		}
	}
}

// buildHunkArrows goes to the previous or the next run of changes, as [ and ] do.
func (view *Viewer) buildHunkArrows(context *ui.Context, window Window) {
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
	other, choice := DiffView, controls.IconChoice{Icon: "file-diff", Name: tipped("The changes")}
	if len(view.Uses) > 0 {
		other, choice = UsesView, controls.IconChoice{Icon: "file-search", Name: tipped("The uses")}
	}
	chosen := 0
	if view.Mode == FileView {
		chosen = 1
	}
	if controls.IconSwitch(context, "view mode", &chosen, []controls.IconChoice{choice, {Icon: "file-code", Name: tipped("The whole file")}}) {
		if chosen == 1 {
			view.SetMode(FileView)
		} else {
			view.SetMode(other)
		}
	}
}

// splitPath cuts a path into its folder and its name.
func splitPath(slashed string) (folder, name string) {
	folder, name = path.Split(slashed)
	return strings.TrimSuffix(folder, "/"), name
}

func statusName(status versioncontrol.Status) string {
	switch status {
	case versioncontrol.Added:
		return "Added"
	case versioncontrol.Deleted:
		return "Deleted"
	case versioncontrol.Renamed:
		return "Renamed"
	case versioncontrol.Copied:
		return "Copied"
	case versioncontrol.TypeChanged:
		return "Type changed"
	}
	return "Modified"
}

func addedWords(count int) string { return fmt.Sprintf("+%d", count) }
func goneWords(count int) string  { return fmt.Sprintf("−%d", count) }
