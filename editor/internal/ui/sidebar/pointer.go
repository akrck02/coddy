package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// followPointer scrolls the rows and answers a click on a row, its enter button or its check.
func (sidebar *Sidebar) followPointer(context *ui.Context, window Window) {
	onBar := sidebar.list.Follow(context, *sidebar.models.Keys, context.Theme.ScrollStep)
	x, y := context.Pointer()
	index := sidebar.list.RowAt(x, y)
	if index >= 0 && !onBar && !sidebar.models.Keyboard.Covered() {
		context.SetPointer(ui.PointerHand)
	}
	if index < 0 || onBar || !sidebar.models.Keys.Clicked() {
		return
	}
	sidebar.Selected = index
	sidebar.models.Keyboard.Focus = pane.SidebarFocus
	row := sidebar.Rows[index]
	switch {
	case sidebar.marks.on(sidebar.Rows, index, serverBadgeMark, x):
		if shower, shows := window.(ServerFiles); shows {
			shower.ShowServerFiles(row.Project)
		}
	case sidebar.marks.on(sidebar.Rows, index, leftOutMark, x):
		if sidebar.LeftOuter != nil {
			sidebar.LeftOuter.Open()
		}
	case row.Kind == ProjectRow && onEnter(sidebar.list.Area, x):
		sidebar.Enter(window, row.Project)
	case sidebar.onCheck(index, x):
		if presser := sidebar.listed.powers.presser; presser != nil {
			presser.Press(workspace.FileReference{Project: row.Project, Path: row.Path}, false)
		}
	default:
		sidebar.activate(window, index)
	}
}

// enterButtonWidth is the room of a hovered project's enter button, in pixels.
const enterButtonWidth float32 = 26

// onEnter tells whether x falls on the button that enters a project, at the right of a list's area.
func onEnter(area draw2d.Rectangle, x float32) bool {
	right := area.Right() - 4 - pane.ScrollBarWidth/2 - 4
	return x >= right-enterButtonWidth && x <= right
}

// onCheck tells whether a click at x on a row fell on its mark, when the mode marks files.
func (sidebar *Sidebar) onCheck(index int, x float32) bool {
	row := sidebar.Rows[index]
	if row.Kind != FileRow || sidebar.listed.listing.Decorate(row).Mark == NoMark {
		return false
	}
	left := rowLeft(sidebar.list.Area, row)
	return x >= left-4 && x <= left+treeIconSize+4
}

// rowLeft is where a row's chevron (or the room for it) starts, in a list's area.
func rowLeft(area draw2d.Rectangle, row Row) float32 {
	return area.X + sidebarMargin + float32(row.Depth)*indentWidth
}

// rowMark is a mark at the right of a project's row that the pointer can land on.
type rowMark int

const (
	serverBadgeMark rowMark = iota
	leftOutMark
)

// markPlace is a mark of one row.
type markPlace struct {
	row  int
	mark rowMark
}

// rowMarks are where each row's marks were painted last, from their left to their right x, so a
// click or the pointer finds them.
type rowMarks map[markPlace][2]float32

// on tells whether x on a row of rows falls on one of its project's marks.
func (marks rowMarks) on(rows []Row, index int, mark rowMark, x float32) bool {
	span, shown := marks[markPlace{index, mark}]
	return shown && index < len(rows) && rows[index].Kind == ProjectRow && x >= span[0] && x <= span[1]
}

// PointedLeftOut is the project whose left-out mark is under the pointer, for the window to say why.
func (sidebar *Sidebar) PointedLeftOut(x, y float32) (project int, found bool) {
	index := sidebar.list.RowAt(x, y)
	if index < 0 || !sidebar.marks.on(sidebar.Rows, index, leftOutMark, x) {
		return -1, false
	}
	return sidebar.Rows[index].Project, true
}
