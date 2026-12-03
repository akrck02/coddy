package viewer

import (
	"fmt"
	"math"
	"strconv"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// gutterMarkWidth is the bar beside a line's number that says it was added or changed.
const gutterMarkWidth float32 = 3

// paint paints the visible rows, the folds among them and the marks along the scroll bar.
func (view *Viewer) paint(context *ui.Context, window Window, drawing *draw2d.List) {
	shown := view.Document
	if shown == nil {
		return
	}
	if shown.Binary || (shown.Error != nil && view.RowCount() == 0) {
		message := "A binary file: nothing to show"
		if !shown.Binary {
			message = view.problem.Of(shown, func(failed *document.Document) string { return failed.Error.Error() })
		}
		drawing.Text(message, view.List.Area.X+24, view.List.Area.Y+32, context.Theme.TextSize, draw2d.Regular, context.Theme.InkQuiet)
		return
	}
	painter := view.startPainting(context, window, drawing)
	view.List.ContentWidth = 0
	drawing.PushClip(painter.area)
	first, last := view.List.Visible()
	for index := first; index < last; index++ {
		top := view.List.RowTop(index)
		baseline := top + (view.List.RowHeight+view.font.ascent-view.font.descent)/2
		if view.layout.isFold(index) {
			painter.fold(view.layout.rows[index], view.layout.shown.foldedLines(), top, baseline)
			continue
		}
		view.layout.shown.paintRow(view, painter, index, top, baseline)
	}
	view.List.PaintBar(drawing, painter.look.ScrollThumb)
	if !view.layout.shown.marksAreGits() || view.ShowsStatus() {
		view.layout.scrollMarks.paint(drawing, painter.look, view.List.BarArea())
	}
	drawing.PopClip()
}

// painting is what every line painted in one frame shares: where the gutter and the code are, and
// the font, the scroll and the words it paints with.
type painting struct {
	context     *ui.Context
	window      Window
	drawing     *draw2d.List
	look        theme.Look
	area        draw2d.Rectangle
	codeArea    draw2d.Rectangle
	numberWidth float32
	gutter      float32
	font        codeFont
	list        *pane.Scroller
	labels      *labels
}

// startPainting measures the gutter, wide enough for the longest number, and the code beside it.
func (view *Viewer) startPainting(context *ui.Context, window Window, drawing *draw2d.List) painting {
	document := view.Document
	area := view.List.Area
	numberWidth := float32(digits(max(len(document.NewLines), len(document.OldLines), 1)))*view.font.charWidth + 16
	gutter := view.layout.shown.gutterWidth(view, numberWidth)
	codeLeft := area.X + gutter + 10
	view.code.left, view.code.width, view.code.charWidth = codeLeft, max(area.Right()-codeLeft-pane.ScrollBarWidth, 0), view.font.charWidth
	return painting{
		context: context, window: window, drawing: drawing, look: view.models.Appearance.Look(), area: area,
		codeArea:    draw2d.Rectangle{X: codeLeft, Y: area.Y, Width: max(area.Right()-codeLeft-pane.ScrollBarWidth, 0), Height: area.Height},
		numberWidth: numberWidth, gutter: gutter, font: view.font, list: &view.List, labels: &view.labels,
	}
}

// digits is how many digits a number of 1 or more is written with, counted without writing it, as
// painting runs every frame.
func digits(number int) int {
	count := 1
	for ; number >= 10; number /= 10 {
		count++
	}
	return count
}

// rowArea is the whole width of the row painted at top.
func (painter painting) rowArea(top float32) draw2d.Rectangle {
	return draw2d.Rectangle{X: painter.area.X, Y: top, Width: painter.area.Width, Height: painter.list.RowHeight}
}

// mark paints a gutter mark: a bar for a line added or changed, a wedge where lines went.
func (painter painting) mark(mark diff.Mark, x, top float32) {
	drawing, look, rowHeight := painter.drawing, painter.look, painter.list.RowHeight
	switch mark {
	case diff.AddedMark:
		drawing.Rectangle(draw2d.Rectangle{X: x, Y: top, Width: gutterMarkWidth, Height: rowHeight}, 0, look.Created, draw2d.Color{}, 0)
	case diff.ModifiedMark:
		drawing.Rectangle(draw2d.Rectangle{X: x, Y: top, Width: gutterMarkWidth, Height: rowHeight}, 0, look.Modified, draw2d.Color{}, 0)
	case diff.RemovedAbove:
		drawing.Rectangle(draw2d.Rectangle{X: x - 1, Y: top - 2, Width: 8, Height: 4}, 2, look.Deleted, draw2d.Color{}, 0)
	case diff.RemovedBelow:
		drawing.Rectangle(draw2d.Rectangle{X: x - 1, Y: top + rowHeight - 2, Width: 8, Height: 4}, 2, look.Deleted, draw2d.Color{}, 0)
	}
}

// number paints a line's number, from 1, right-aligned in a column width wide; 0 paints nothing.
func (painter painting) number(number int, left, width, baseline float32, colour draw2d.Color) {
	if number <= 0 {
		return
	}
	text := painter.labels.number(number)
	x := left + width - 8 - float32(len(text))*painter.font.charWidth
	painter.drawing.Text(text, x, baseline, painter.font.size, draw2d.Mono, colour)
}

// code paints a line's coloured pieces, shifted by the sideways scroll and cut at the code's area.
func (painter painting) code(line highlight.Line, baseline float32) {
	area, font := painter.codeArea, painter.font
	width := float32(line.Columns) * font.charWidth
	painter.list.ContentWidth = max(painter.list.ContentWidth, width)
	painter.drawing.PushClip(area)
	for _, span := range line.Spans {
		x := area.X + float32(span.Column)*font.charWidth - painter.list.OffsetX
		if x > area.Right() {
			break
		}
		if x+float32(len(span.Text))*font.charWidth < area.X || isBlank(span.Text) {
			continue
		}
		painter.drawing.Text(span.Text, x, baseline, font.size, draw2d.Mono, painter.look.Syntax.Colour(span.Kind))
	}
	painter.drawing.PopClip()
}

func isBlank(text string) bool {
	for index := 0; index < len(text); index++ {
		if text[index] != ' ' {
			return false
		}
	}
	return true
}

// commentGap is how many characters of room are left between a line's code and its comment.
const commentGap = 3

// TODO(akrck02): a comment longer than the room left is cut at the view's edge; a card on hover
// could show it whole, with its replies.

// comment paints a comment beside a line's code, columns wide; "" paints nothing.
func (painter painting) comment(words string, columns int, gutterX, baseline float32) {
	if words == "" {
		return
	}
	palette, font := painter.context.Theme, painter.font
	top := baseline - font.ascent
	painter.drawing.Icon("message-square", gutterX, top+(font.ascent+font.descent-12)/2, 12, palette.Primary)
	x := painter.codeArea.X + float32(columns+commentGap)*font.charWidth - painter.list.OffsetX
	painter.drawing.PushClip(painter.codeArea)
	painter.drawing.Text(words, x, baseline, palette.SmallTextSize, draw2d.Regular, palette.InkQuiet)
	painter.drawing.PopClip()
}

// columnsArea is the part of a row from one screen column to another, shrunk by inset above and
// below, as the washes behind words and selections cover.
func (painter painting) columnsArea(from, to int, top, inset float32) draw2d.Rectangle {
	charWidth := painter.font.charWidth
	x := painter.codeArea.X + float32(from)*charWidth - painter.list.OffsetX
	return draw2d.Rectangle{X: x, Y: top + inset, Width: float32(to-from) * charWidth, Height: painter.list.RowHeight - 2*inset}
}

// fold paints the row that stands for lines folded away, saying how many and what they are.
func (painter painting) fold(row diff.Row, what string, top, baseline float32) {
	palette, area := painter.context.Theme, painter.area
	rowHeight := painter.list.RowHeight
	painter.drawing.Rectangle(painter.rowArea(top), 0, painter.look.Hover.WithAlpha(0.6), draw2d.Color{}, 0)
	painter.drawing.Icon("unfold-vertical", area.X+painter.gutter-20, top+(rowHeight-12)/2, 12, palette.InkQuiet)
	label := painter.labels.fold(foldLabel{row.Folded, what})
	painter.drawing.Text(label, painter.codeArea.X, baseline, palette.SmallTextSize, draw2d.Regular, palette.InkQuiet)
}

// labels are the words painting needs every frame, each made once, the first time it shows.
type labels struct {
	numbers map[int]string
	folds   map[foldLabel]string
}

// foldLabel is what a fold's words say: how many lines it holds, and what lines they are.
type foldLabel struct {
	lines int
	what  string
}

// number is a line's number in words.
func (made *labels) number(number int) string {
	if text, found := made.numbers[number]; found {
		return text
	}
	if made.numbers == nil {
		made.numbers = map[int]string{}
	}
	text := strconv.Itoa(number)
	made.numbers[number] = text
	return text
}

// fold is a fold's words: "12 unchanged lines".
func (made *labels) fold(label foldLabel) string {
	if words, found := made.folds[label]; found {
		return words
	}
	if made.folds == nil {
		made.folds = map[foldLabel]string{}
	}
	words := fmt.Sprintf("%d %s", label.lines, label.what)
	made.folds[label] = words
	return words
}

// The code's size: 13 pixels to start with, and how far a zoom may take it.
const (
	defaultCodeSize float32 = 13
	smallestCode    float32 = 8
	largestCode     float32 = 32
)

// codeFont is the code's monospaced font: the size it is painted at, and what one character
// measures at that size, measured again only when the size changes.
type codeFont struct {
	size      float32
	measured  float32 // the size charWidth, ascent and descent were measured at
	charWidth float32 // every column's width
	ascent    float32
	descent   float32
	zoomWheel float32 // the wheel turned with Command, not yet a step of zoom
}

// measure measures a character of the code when its size changed.
func (font *codeFont) measure(context *ui.Context) {
	if font.measured == font.size && font.charWidth > 0 {
		return
	}
	font.measured = font.size
	metrics := context.Measurer().MeasureText("M", font.size, draw2d.Mono, 1)
	font.charWidth, font.ascent, font.descent = metrics.Width, metrics.Ascent, metrics.Descent
}

// Zoom makes the code a pixel larger (step 1) or smaller (−1), or brings it back to its first size
// (0); the line at the top stays at the top.
func (view *Viewer) Zoom(step int) {
	size := defaultCodeSize
	if step != 0 {
		size = min(max(view.font.size+float32(step), smallestCode), largestCode)
	}
	if size == view.font.size {
		return
	}
	previous := view.List.RowHeight
	view.font.size = size
	// lines keep the room the first size has: 22 pixels for 13
	view.List.RowHeight = float32(math.Round(float64(size * codeRowHeight / defaultCodeSize)))
	view.List.Offset *= view.List.RowHeight / previous
	view.List.OffsetX *= view.List.RowHeight / previous
}

// CodeSize is the size the code is painted at, in pixels.
func (view *Viewer) CodeSize() float32 { return view.font.size }

// zoomSteps are the steps of zoom of the wheel turned with Command held, over the code or not:
// a step per notch, as a trackpad's movements add up to one.
func (font *codeFont) zoomSteps(keys frame.Keys, over bool) int {
	if !keys.Command() || !over {
		font.zoomWheel = 0
		return 0
	}
	_, vertical := keys.Wheel()
	font.zoomWheel += vertical
	steps := int(font.zoomWheel) // whole notches, toward 0, the rest kept for the next frame
	font.zoomWheel -= float32(steps)
	return steps
}
