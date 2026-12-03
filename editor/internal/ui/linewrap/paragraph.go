package linewrap

import (
	"strings"

	ui "github.com/akrck02/go-ui"
)

// Paragraph draws a text as a paragraph wrapped to its box's width, each word a piece of a box
// that wraps, as go-ui draws each text on one line; the room between two words is a space of the
// text's own font. A word wider than the box is cut with "…". Unlike Lines, it needs no width
// before drawing, and it allocates nothing for the words.
func Paragraph(context *ui.Context, text string, style ui.TextStyle) {
	size := style.Size
	if size == 0 {
		size = context.Theme.TextSize
	}
	space := context.Measurer().MeasureText(" ", size, style.Weight, 0).Width
	context.Frame(ui.Layout{Width: ui.Grow(), Gap: space, Wrap: true}, ui.Look{Clip: true}, func() {
		for word := range strings.FieldsSeq(text) {
			context.Text(word, style)
		}
	})
}
