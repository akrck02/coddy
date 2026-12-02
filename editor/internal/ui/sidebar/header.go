package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// buildHeader names the mode, says how far it has gone if it can, and offers its buttons.
func (sidebar *Sidebar) buildHeader(context *ui.Context, window Window) {
	palette := context.Theme
	title := sidebar.listed.listing.Name()
	titleStyle := ui.TextStyle{Weight: draw2d.Medium, Color: palette.InkSoft}
	context.Text(title, titleStyle)
	room := headerRoom(sidebar.Width) - context.TextWidth(title, titleStyle) - toolButtonWidth*2 - headerGap*3
	if header := sidebar.header; header != "" {
		progressStyle := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet}
		if progress := context.Elide(header, progressStyle, room); progress != "" {
			context.Text(progress, progressStyle)
		}
	}
	context.Spacer()
	buildChangedFilter(context, sidebar.models.Keyboard.Binding("only-changes"), sidebar.listed.onlyChanged)
	sidebar.buildFoldButton(context, window)
}

// buildFoldButton folds everything listed while something is open, and opens it all otherwise.
func (sidebar *Sidebar) buildFoldButton(context *ui.Context, window Window) {
	if sidebar.anyOpen {
		if context.ToolButton("chevrons-down-up", "", "Collapse all", false) {
			sidebar.listed.setAllOpen(sidebar.Entered, false)
			sidebar.Stale = true
		}
		return
	}
	if context.ToolButton("chevrons-up-down", "", "Expand all", false) {
		sidebar.listed.setAllOpen(sidebar.Entered, true)
		sidebar.Stale = true
	}
}

// buildEnteredHeader names the project the sidebar is in, with the way back to every project.
func (sidebar *Sidebar) buildEnteredHeader(context *ui.Context, window Window) {
	palette := context.Theme
	index := sidebar.models.Workspace.ProjectIndex(sidebar.Entered)
	if index < 0 {
		return
	}
	project := sidebar.models.Workspace.Projects[index]
	back := sidebar.models.Keyboard.Binding("leave-project")
	back.Description = "Every project"
	if controls.ActionButton(context, back, false) {
		return
	}
	var decoration Decoration // a project without changes counts none
	if len(project.Changes) > 0 {
		decoration = sidebar.listed.decorate(Row{Kind: ProjectRow, Project: index, Changed: len(project.Changes)}, sidebar.ShowsStatus())
	}
	count, countStyle := enteredCount(context, decoration)
	// room for the name and branch once the buttons and the count have theirs
	room := headerRoom(sidebar.Width) - 2*(toolButtonWidth+headerGap) // going back, and folding
	if count != "" {
		room -= context.TextWidth(count, countStyle) + headerGap
	}
	if !sidebar.listed.listing.ChangesOnly() {
		room -= toolButtonWidth + headerGap
	}
	nameStyle := ui.TextStyle{Weight: draw2d.Medium}
	name := context.Elide(project.Name, nameStyle, room)
	context.Text(name, nameStyle)
	room -= context.TextWidth(name, nameStyle) + headerGap
	branchStyle := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet}
	if branch := context.Elide(project.Branch, branchStyle, room); len([]rune(branch)) > 3 {
		context.Text(branch, branchStyle)
	}
	context.Spacer()
	if count != "" {
		context.Text(count, countStyle)
	}
	buildChangedFilter(context, sidebar.models.Keyboard.Binding("only-changes"), sidebar.listed.onlyChanged)
	sidebar.buildFoldButton(context, window)
}

// enteredCount is what the mode counts in the project entered, from its row's decoration, and its style.
func enteredCount(context *ui.Context, decoration Decoration) (string, ui.TextStyle) {
	palette := context.Theme
	count, countStyle := "", ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Mono, Color: palette.Warning}
	if len(decoration.Words) > 0 {
		count, countStyle.Color = decoration.Words[0].Text, decoration.Words[0].Ink.colour(palette)
	}
	if decoration.Progress != nil {
		countStyle.Color = palette.InkQuiet // the header keeps the bar's colour for the rows
	}
	return count, countStyle
}

// The sidebar's header: its padding, the gap between its parts and an icon button's width.
const (
	headerPadding   float32 = 14
	headerGap       float32 = 8
	toolButtonWidth float32 = 28 // Go UI's ToolButton: square, as tall as a control
)

// headerRoom is the width inside the header of a sidebar width wide, less a little for the pane's resize edge.
func headerRoom(width float32) float32 {
	return width - 2*headerPadding - 4
}

// SetFilter lists only what a filter finds, or everything again for an empty one.
func (sidebar *Sidebar) SetFilter(filter string) {
	sidebar.listed.filter = filter
	sidebar.Selected = 0
	sidebar.list.Offset = 0
	sidebar.Stale = true
}

// buildFilter is the path filter's field: Enter takes the keyboard to the first file found.
func (sidebar *Sidebar) buildFilter(context *ui.Context, window Window) {
	palette := context.Theme
	pill := ui.Look{Fill: palette.Sunken, Radius: 6}
	context.Box(ui.Layout{Width: ui.Grow(), Padding: ui.Padding{Left: headerPadding, Right: headerPadding, Bottom: 6}}, func() {
		context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(28), Padding: ui.PadXY(8, 0), Gap: 6, AlignY: ui.Center}, pill, func() {
			context.IconSized("search", 14, palette.InkQuiet)
			if sidebar.FilterAsked {
				context.FocusField("filter")
				sidebar.FilterAsked = false
			}
			filter := sidebar.listed.filter
			submitted := context.EntryField("filter", &filter, ui.TextFieldOptions{Placeholder: "Filter projects and files (⌥F)", Plain: true,
				Width: ui.Grow(), Size: palette.SmallTextSize})
			if filter != sidebar.listed.filter {
				sidebar.SetFilter(filter)
			}
			if sidebar.listed.filter != "" && context.ToolButton("x", "", "Clear the filter", false) {
				sidebar.SetFilter("")
			}
			if submitted {
				sidebar.Rebuild(window)
				sidebar.selectFirst(func(row Row) bool { return row.Kind == FileRow })
				sidebar.models.Keyboard.Focus = pane.SidebarFocus
			}
		})
	})
}
