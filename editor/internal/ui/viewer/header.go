package viewer

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// header is what the file's title bar keeps between frames: the folders that fit, the counts'
// words, and when the file was saved last.
type header struct {
	crumbs      kept.Value[crumbsKey, []string]
	added, gone kept.Words[int]
	savedAt     time.Time
}

// BuildTitle names the file open as a breadcrumb, and how it changed, in room pixels at most;
// compact drops the project and the status's word, and the folders nearest the file stay longest.
func (view *Viewer) BuildTitle(context *ui.Context, window Window, room float32, compact bool) {
	view.buildPath(context, window, room, compact)
	if view.Document == nil {
		context.Caption("Reading…")
		return
	}
	if view.Document.Changed && view.showsStatus(window) {
		view.buildChange(context, compact)
	}
}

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
	if view.IsMarkdown() && !document.Binary {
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
	if view.IsMarkdown() && !document.Binary {
		width += 40
	}
	if reviewing && document.Changed && !view.Formatted() {
		width += 260 // the arrows, the fold, the view and the viewed buttons
	}
	return width
}

// titleRoom is the width left for the file's folder once the rest of the title has its room.
func (view *Viewer) titleRoom(context *ui.Context, room float32, name string, compact bool) float32 {
	room -= context.TextWidth(name, ui.TextStyle{Weight: draw2d.Medium}) + 40
	if !compact {
		room -= context.TextWidth(view.Project.Name, ui.TextStyle{Color: context.Theme.InkQuiet}) + 20
	}
	if view.Document != nil && view.Document.Changed {
		room -= 70 // the counts
		if !compact {
			room -= 70 // the status's word
		}
	}
	return room
}

// buildPath writes the project, the folder and the file's name, coloured by how it changed.
func (view *Viewer) buildPath(context *ui.Context, window Window, room float32, compact bool) {
	palette := context.Theme
	document := view.Document
	folder, name := splitPath(view.Reference.Path)
	quiet := ui.TextStyle{Color: palette.InkQuiet}
	room = view.titleRoom(context, room, name, compact)
	if !compact {
		context.Text(view.Project.Name, quiet)
		controls.CrumbChevron(context)
	}
	for _, crumb := range view.crumbsOf(context, folder, room) {
		controls.CrumbText(context, crumb)
		controls.CrumbChevron(context)
	}
	nameInk := palette.Ink
	if document != nil && document.Changed && view.showsStatus(window) {
		nameInk = controls.StatusColour(palette, document.Change.Status)
	}
	context.Text(name, ui.TextStyle{Weight: draw2d.Medium, Color: nameInk})
	if view.Unsaved() {
		context.Text("●", ui.TextStyle{Color: palette.InkSoft}) // changes not saved
		return
	}
	view.buildSavedMark(context)
}

// The check shown after a save: how long, how long of that it fades, its size in pixels.
const (
	savedMarkTime       = 1200 * time.Millisecond
	savedMarkFade       = 600 * time.Millisecond
	savedMarkSizePixels = 14
	savedMarkFrame      = 30 * time.Millisecond
)

// buildSavedMark shows a fading check where the dot of unsaved changes was.
func (view *Viewer) buildSavedMark(context *ui.Context) {
	shown := savedMarkAt(time.Since(view.header.savedAt))
	if shown <= 0 {
		return
	}
	context.IconSized("check", savedMarkSizePixels, context.Theme.Positive.WithAlpha(shown))
	context.RequestFrame(savedMarkFrame)
}

// savedMarkAt is the check's opacity a while after the save.
func savedMarkAt(elapsed time.Duration) float32 {
	if elapsed < 0 || elapsed >= savedMarkTime {
		return 0
	}
	fading := elapsed - (savedMarkTime - savedMarkFade)
	if fading <= 0 {
		return 1
	}
	return 1 - float32(fading)/float32(savedMarkFade)
}

// crumbWidth is what a crumb takes besides its text: padding, chevron and a 6-pixel gap each side.
const crumbWidth = 2*controls.CrumbPadding + controls.CrumbChevronSize + 2*6

// gathered stands for the folders of a breadcrumb left out for room.
const gathered = "…"

// crumbsKey is what a folder's crumbs are laid out for.
type crumbsKey struct {
	folder     string
	room, size float32
}

// crumbsOf lays a folder's crumbs out again only when the folder, room or text size changed.
func (view *Viewer) crumbsOf(context *ui.Context, folder string, room float32) []string {
	return view.header.crumbs.Of(crumbsKey{folder, room, context.Theme.TextSize}, func(key crumbsKey) []string {
		quiet := ui.TextStyle{Color: context.Theme.InkQuiet}
		width := func(text string) float32 { return context.TextWidth(text, quiet) }
		return crumbs(key.folder, width, key.room)
	})
}

// crumbs are a folder's names that fit in room pixels, nearest the file first, the rest one "…".
func crumbs(folder string, width func(string) float32, room float32) []string {
	if folder == "" {
		return nil
	}
	folders := strings.Split(strings.Trim(folder, "/"), "/")
	used, first := float32(0), len(folders)
	for first > 0 {
		next := used + width(folders[first-1]) + crumbWidth
		reserve := float32(0)
		if first > 1 {
			reserve = width(gathered) + crumbWidth // the others must still be told of
		}
		if next+reserve > room {
			break
		}
		used, first = next, first-1
	}
	var shown []string
	if first > 0 {
		shown = append(shown, gathered)
	}
	return append(shown, folders[first:]...)
}

// showsStatus tells whether the file says how it changed: always in a diff, else as the window says.
func (view *Viewer) showsStatus(window Window) bool {
	return view.Mode == DiffView || window.ShowsStatus()
}

func (view *Viewer) buildEmpty(context *ui.Context, window Window) {
	palette := context.Theme
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), AlignX: ui.Center, AlignY: ui.Center, Gap: 14}, func() {
		context.IconSized("files", 40, palette.InkQuiet.WithAlpha(0.5))
		if len(view.models.Workspace.Projects) == 0 {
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

// buildChange says how the file changed: its status, its former path, the lines added and gone.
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
		context.Text(view.header.added.Of(view.Added, addedWords), ui.TextStyle{Color: palette.Positive, Weight: draw2d.Mono, Size: palette.SmallTextSize})
	}
	if view.Gone > 0 {
		context.Text(view.header.gone.Of(view.Gone, goneWords), ui.TextStyle{Color: palette.Danger, Weight: draw2d.Mono, Size: palette.SmallTextSize})
	}
}

// buildViewButtons offers the ways to show a changed file; a narrow view drops the folding's word.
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
		if context.ToolButton(button.Icon, "", button.Tip, button.On) {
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
