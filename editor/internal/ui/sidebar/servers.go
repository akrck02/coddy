package sidebar

import (
	"fmt"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/go-renderer/draw2d"
)

// serverBadge says which language servers wrote files in a project and how many, "jdtls · 4"; "" for none.
func serverBadge(project *project.Project) string {
	counts := map[string]int{}
	for _, file := range project.ServerFiles {
		counts[file.Server]++
	}
	var parts []string
	for server, count := range counts {
		parts = append(parts, fmt.Sprintf("%s · %d", server, count))
	}
	sort.Strings(parts)
	return strings.Join(parts, "  ")
}

// paintServerBadge draws a project's dashed badge of server files, keeps where it is for a click,
// and moves the row's right side left of it.
func (sidebar *Sidebar) paintServerBadge(side *rightSide, row Row, index int, top float32) {
	words := sidebar.serverBadges[index]
	if words == "" {
		return
	}
	palette := side.painter.context.Theme
	small := palette.SmallTextSize
	width := side.painter.context.Measurer().MeasureText(words, small, draw2d.Mono, 1).Width + 12
	box := draw2d.Rectangle{X: side.right - width, Y: top + 4, Width: width, Height: RowHeight - 8}
	paintDashedBox(side.painter.drawing, box, palette.InkQuiet.WithAlpha(0.7))
	side.painter.drawing.Text(words, box.X+6, side.baseline, small, draw2d.Mono, palette.InkQuiet)
	sidebar.marks[markPlace{index, serverBadgeMark}] = [2]float32{box.X, box.Right()}
	side.right = box.X - 8
}

// paintDashedBox draws a rectangle's outline in dashes, one pixel thick.
func paintDashedBox(drawing *draw2d.List, box draw2d.Rectangle, colour draw2d.Color) {
	const dash, gap = 3, 2
	for x := box.X; x < box.Right(); x += dash + gap {
		length := min(dash, box.Right()-x)
		drawing.Rectangle(draw2d.Rectangle{X: x, Y: box.Y, Width: length, Height: 1}, 0, colour, draw2d.Color{}, 0)
		drawing.Rectangle(draw2d.Rectangle{X: x, Y: box.Bottom() - 1, Width: length, Height: 1}, 0, colour, draw2d.Color{}, 0)
	}
	for y := box.Y; y < box.Bottom(); y += dash + gap {
		length := min(dash, box.Bottom()-y)
		drawing.Rectangle(draw2d.Rectangle{X: box.X, Y: y, Width: 1, Height: length}, 0, colour, draw2d.Color{}, 0)
		drawing.Rectangle(draw2d.Rectangle{X: box.Right() - 1, Y: y, Width: 1, Height: length}, 0, colour, draw2d.Color{}, 0)
	}
}

// LeftOuter is a window whose language servers leave some projects out: the sidebar marks them.
type LeftOuter interface {
	// LeftOut says why the servers leave a project out; "" when none does.
	LeftOut(project int) string
	// ShowServers shows the servers panel, which lists them.
	ShowServers()
}

// leftOutIcon is the size of a left-out project's mark, in pixels.
const leftOutIcon = 13

// paintLeftOutMark draws the crossed-out bolt of a project the servers leave out, keeping its place.
func (sidebar *Sidebar) paintLeftOutMark(side *rightSide, row Row, index int, top float32) {
	window, marks := side.painter.window.(LeftOuter)
	if !marks || window.LeftOut(row.Project) == "" {
		return
	}
	x := side.right - leftOutIcon
	side.painter.drawing.Icon("zap-off", x, top+(RowHeight-leftOutIcon)/2, leftOutIcon, side.painter.context.Theme.Warning)
	sidebar.marks[markPlace{index, leftOutMark}] = [2]float32{x - 3, x + leftOutIcon + 3}
	side.right = x - 8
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

// markAreas are where each row's marks were painted last, from their left to their right x, so a
// click or the pointer finds them.
type markAreas map[markPlace][2]float32

// onMark tells whether x on a row falls on one of its project's marks.
func (sidebar *Sidebar) onMark(index int, mark rowMark, x float32) bool {
	span, shown := sidebar.marks[markPlace{index, mark}]
	return shown && index < len(sidebar.Rows) && sidebar.Rows[index].Kind == ProjectRow && x >= span[0] && x <= span[1]
}

// PointedLeftOut is the project whose left-out mark is under the pointer, for the window to say why.
func (sidebar *Sidebar) PointedLeftOut(x, y float32) (project int, found bool) {
	index := sidebar.list.RowAt(x, y)
	if index < 0 || !sidebar.onMark(index, leftOutMark, x) {
		return -1, false
	}
	return sidebar.Rows[index].Project, true
}
