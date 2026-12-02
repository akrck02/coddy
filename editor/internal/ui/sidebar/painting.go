package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// painting is what every row painted in one frame shares.
type painting struct {
	context  *ui.Context
	window   Window
	projects []*project.Project
	drawing  *draw2d.List
	look     theme.Look
	metrics  draw2d.TextMetrics
	pointerX float32
	// focused tells whether the sidebar has the keyboard; opened is the file the viewer shows
	focused bool
	opened  *pane.Opened
	hovered int
	// declarations is nil when the window reads no declarations
	declarations DeclarationReader
	// the rows, what is worked out from them, and where their marks are painted
	rows        []Row
	decorations []Decoration
	badges      []string
	marks       rowMarks
	list        *pane.Scroller
	selected    int
	leftOuter   LeftOuter
	showsStatus bool
}

// rowText is what a row's name is drawn with: where it starts, its words, its weight and its ink.
type rowText struct {
	x      float32
	label  string
	weight draw2d.Weight
	ink    draw2d.Color
}

// paint draws the rows in sight, or why there are none, and the scroll bar.
func (sidebar *Sidebar) paint(context *ui.Context, window Window, drawing *draw2d.List) {
	painter := sidebar.startPainting(context, window, drawing)
	area := sidebar.list.Area
	drawing.PushClip(area)
	first, last := sidebar.list.Visible()
	for index := first; index < last; index++ {
		painter.row(index)
	}
	if len(sidebar.Rows) == 0 {
		message := "No projects open: press o to open a folder"
		if sidebar.models.Workspace.Reading() > 0 {
			message = "Reading the projects…"
		}
		drawing.Text(message, area.X+16, area.Y+24, context.Theme.TextSize, draw2d.Regular, context.Theme.InkQuiet)
	}
	sidebar.list.PaintBar(drawing, painter.look.ScrollThumb)
	drawing.PopClip()
	if sidebar.Declarations != nil && sidebar.Declarations.ReadingDeclarations() {
		context.RequestFrame(0) // the next frame starts reading the files that came into sight
	}
}

// startPainting gathers what this frame's rows share; no row is hovered while a dialog takes the pointer.
func (sidebar *Sidebar) startPainting(context *ui.Context, window Window, drawing *draw2d.List) painting {
	pointerX, pointerY := context.Pointer()
	if sidebar.marks == nil {
		sidebar.marks = rowMarks{}
	}
	clear(sidebar.marks)
	if sidebar.decoratedWithoutStatus == sidebar.ShowsStatus() {
		// git's status was hidden or shown since the rows were made
		sidebar.decorations = sidebar.listed.decorations(sidebar.Rows, sidebar.ShowsStatus(), sidebar.decorations)
		sidebar.decoratedWithoutStatus = !sidebar.ShowsStatus()
	}
	hovered := -1
	if !sidebar.models.Keyboard.Covered() {
		hovered = sidebar.list.RowAt(pointerX, pointerY)
	}
	return painting{
		context: context, window: window, projects: sidebar.models.Workspace.Projects, drawing: drawing, look: sidebar.models.Appearance.Look(),
		metrics:  context.Measurer().MeasureText("Ag", context.Theme.TextSize, draw2d.Regular, 1),
		pointerX: pointerX, hovered: hovered, declarations: sidebar.Declarations,
		rows: sidebar.Rows, decorations: sidebar.decorations, badges: sidebar.serverBadges, marks: sidebar.marks,
		list: &sidebar.list, selected: sidebar.Selected, leftOuter: sidebar.LeftOuter, showsStatus: sidebar.ShowsStatus(),
		focused: sidebar.models.Keyboard.Focus == pane.SidebarFocus, opened: sidebar.models.Opened,
	}
}

// RowArea is where a row is painted, less the scroll bar.
func (sidebar *Sidebar) RowArea(index int) draw2d.Rectangle {
	area := sidebar.list.Area
	return draw2d.Rectangle{X: area.X, Y: sidebar.list.RowTop(index), Width: area.Width - pane.ScrollBarWidth, Height: RowHeight}
}

// row draws one row: its background, its icons, what it shows on the right and its name.
func (painter painting) row(index int) {
	palette := painter.context.Theme
	area := painter.list.Area
	row := painter.rows[index]
	top := painter.list.RowTop(index)
	rowArea := draw2d.Rectangle{X: area.X + 4, Y: top + 1, Width: area.Width - 8 - pane.ScrollBarWidth/2, Height: RowHeight - 2}
	painter.background(index, rowArea)
	baseline := top + (RowHeight+painter.metrics.Ascent-painter.metrics.Descent)/2
	text := rowText{x: rowLeft(area, row), label: row.Label, weight: draw2d.Regular, ink: palette.Ink}
	if row.Quiet {
		text.ink = palette.InkQuiet
	}
	iconTop := top + (RowHeight-treeIconSize)/2
	switch row.Kind {
	case ProjectRow, FolderRow:
		text = paintFolderIcons(painter, row, text, iconTop)
	case FileRow:
		text = paintFileIcons(painter, row, painter.decorations[index], text, iconTop)
	case NoteRow:
		text.ink = palette.InkQuiet
	}
	right := rowArea.Right() - 8
	if row.Kind == ProjectRow && index == painter.hovered {
		right = painter.enterButton(rowArea, top)
	}
	right = painter.right(row, index, right, baseline, top)
	painter.drawing.PushClip(draw2d.Rectangle{X: area.X, Y: top, Width: max(right-area.X-8, 0), Height: RowHeight})
	paintRowName(painter, row, text, baseline)
	painter.drawing.PopClip()
}

// background marks the row selected, a file open, or the row under the pointer.
func (painter painting) background(index int, rowArea draw2d.Rectangle) {
	row := painter.rows[index]
	look := painter.look
	reference := workspace.FileReference{Project: row.Project, Path: row.Path}
	isOpen := row.Kind == FileRow && painter.opened.Is(reference)
	state := controls.RowPlain
	switch {
	case index == painter.selected && painter.focused:
		state = controls.RowChosen
	case index == painter.selected, isOpen:
		state = controls.RowChosenQuietly // the selection of a pane without the keyboard
	case index == painter.hovered:
		state = controls.RowHovered
	}
	controls.PaintRowBackground(painter.drawing, look, rowArea, sidebarRowRadius, state)
}

// sidebarRowRadius is how round a row's background is, in pixels.
const sidebarRowRadius = 5

// enterButton draws the hovered project's enter button, and returns where the row's right ends.
func (painter painting) enterButton(rowArea draw2d.Rectangle, top float32) float32 {
	button := draw2d.Rectangle{X: rowArea.Right() - 4 - enterButtonWidth, Y: top + 3, Width: enterButtonWidth, Height: RowHeight - 6}
	if onEnter(painter.list.Area, painter.pointerX) {
		painter.drawing.Rectangle(button, 4, painter.look.Chosen, draw2d.Color{}, 0)
	}
	painter.drawing.Icon("arrow-right-to-line", button.X+(enterButtonWidth-14)/2, top+(RowHeight-14)/2, 14, painter.context.Theme.InkSoft)
	return button.X - 6
}

// paintRowName draws a row's name, and a project's branch after it.
func paintRowName(painter painting, row Row, text rowText, baseline float32) {
	palette := painter.context.Theme
	painter.drawing.Text(text.label, text.x, baseline, palette.TextSize, text.weight, text.ink)
	if row.Kind != ProjectRow {
		return
	}
	labelWidth := painter.context.Measurer().MeasureText(row.Label, palette.TextSize, text.weight, 1).Width
	project := painter.projects[row.Project]
	if project.Branch != "" {
		painter.drawing.Text(project.Branch, text.x+labelWidth+8, baseline, palette.SmallTextSize, draw2d.Regular, palette.InkQuiet)
	}
}
