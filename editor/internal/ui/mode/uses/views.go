package uses

import (
	"fmt"

	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// view is how the uses are shown: as a list, or as one of the two graphs over the viewer.
type view int

const (
	listView view = iota
	nameView
	projectsView
)

// staleNote is what the tab says once files changed on disk since the search.
const staleNote = "stale: files changed · ⌥R searches again"

// viewNames name the views, for the help and the tabs.
var viewNames = []string{"a list", "a graph of the name", "a graph of the repositories"}

// viewIDs are the IDs of the actions that show each view, in the order of viewNames.
var viewIDs = []string{"view-1", "view-2", "view-3"}

// BuildOverViewer shows the views' tabs over the viewer, and the graph chosen in its place; it
// tells whether a graph took the viewer's place.
func (uses *Mode) BuildOverViewer(context *ui.Context) bool {
	if uses.found.name == "" {
		return false
	}
	uses.buildTabs(context)
	switch uses.view {
	case nameView:
		uses.buildNameGraph(context)
		return true
	case projectsView:
		uses.projectsGraph.build(context, uses.window, uses.models, &uses.found)
		return true
	}
	return false
}

// Covers tells whether a graph takes the viewer's place.
func (uses *Mode) Covers() bool { return uses.found.name != "" && uses.view != listView }

// buildTabs is the bar over the viewer: the name searched, how far the search is, and the views.
func (uses *Mode) buildTabs(context *ui.Context) {
	palette := context.Theme
	look := uses.models.Appearance.Look()
	context.Frame(ui.Layout{Width: ui.Grow(), Padding: ui.PadXY(16, 6), Gap: 10, AlignY: ui.Center}, ui.Look{Fill: look.Editor}, func() {
		context.IconSized("scan-search", 14, palette.InkQuiet)
		context.Text(uses.found.name, ui.TextStyle{Weight: draw2d.Bold})
		context.Text(uses.tabWords.Of(uses.found.tally(), tabTitle), ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft})
		if uses.stale {
			context.Text(staleNote, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.Warning})
		}
		uses.buildNote(context)
		chosen := int(uses.view)
		if context.IconTabs("uses view", &chosen, []ui.IconTab{
			{Icon: "list", Name: uses.viewTip(0, "The uses, file by file")},
			{Icon: "share-2", Name: uses.viewTip(1, "Who uses the name")},
			{Icon: "network", Name: uses.viewTip(2, "The repositories and what they depend on")},
		}) {
			uses.view = view(chosen)
		}
	})
	context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: look.Hover}, nil)
}

// viewTip is what the switch's icon of a view says: what it shows and the key that shows it.
func (uses *Mode) viewTip(index int, description string) string {
	showing := uses.window.OwnBinding(viewIDs[index])
	showing.Description = description
	return showing.Tip()
}

// BuildInsteadOfAFile shows, while no file is open, how to search, or what the search found.
func (uses *Mode) BuildInsteadOfAFile(context *ui.Context) bool {
	palette := context.Theme
	look := uses.models.Appearance.Look()
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), Padding: ui.PadXY(40, 32), Gap: 6},
		ui.Look{Fill: look.Editor}, func() {
			context.Text("Uses", ui.TextStyle{Size: palette.HeadingSize, Weight: draw2d.Bold})
			if uses.found.name == "" {
				context.Text("Put the caret on a name, or click it, and press ⌥F7: its uses across the projects open are listed here.",
					ui.TextStyle{Color: palette.InkSoft})
				return
			}
			context.Text(uses.pageWords.Of(uses.found.tally(), pageTitle), ui.TextStyle{Color: palette.InkSoft})
			context.Caption("n / ⇧N go through the uses · v ticks one as seen · r searches again · ⇧1 ⇧2 ⇧3 the list and the graphs")
		})
	return true
}

// buildNote says how the search goes, cut with "…" to the room before the views' buttons so it
// cannot push them out, its whole in a tooltip.
func (uses *Mode) buildNote(context *ui.Context) {
	if uses.note == "" {
		context.Spacer()
		return
	}
	palette := context.Theme
	uses.noteContext, uses.noteStyle = context, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.Primary}
	if uses.notePainter == nil {
		uses.notePainter = uses.paintNote
	}
	layout := ui.Layout{Width: ui.Grow(), Height: ui.Fixed(palette.SmallTextSize * 1.6)}
	context.Clickable("uses note", layout, ui.Looks{}, func() { context.Paint(layout, uses.notePainter) })
	context.Tooltip(uses.note)
}

// paintNote paints the note in the area it was laid out in, cut to its width.
func (uses *Mode) paintNote(area draw2d.Rectangle, drawing *draw2d.List) {
	style := uses.noteStyle
	if fitted := uses.noteContext.Elide(uses.note, style, area.Width); fitted != "" {
		drawing.Text(fitted, area.X, area.Y+(area.Height+style.Size*0.7)/2, style.Size, draw2d.Regular, style.Color)
	}
}

// usesTally is what the titles of the uses count, so they are written again only when it changes.
type usesTally struct {
	name                         string
	uses, files, seen, probables int
}

// tabTitle is the tab's count of the uses: "4 uses in 3 files · 1 of 4 seen".
func tabTitle(tally usesTally) string {
	return fmt.Sprintf("%d uses in %d files · %s", tally.uses, tally.files, headerOf(tally))
}

// pageTitle is the page's count of the uses, with the name searched.
func pageTitle(tally usesTally) string {
	return fmt.Sprintf("%d uses of %s in %d files · %s", tally.uses, tally.name, tally.files, headerOf(tally))
}
