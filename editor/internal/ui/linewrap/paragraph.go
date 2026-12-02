package linewrap

import (
	"strings"

	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// spaceWidth and monoSpaceWidth are how wide a space is, in ems, in a proportional and a code font
const (
	spaceWidth     = 0.28
	monoSpaceWidth = 0.6
)

// Paragraph draws a text as a paragraph wrapped to its box's width, each word a piece of a box
// that wraps, as go-ui draws each text on one line. A word wider than the box is cut with "…".
// Unlike Lines, it needs no width before drawing, and it allocates nothing for the words.
func Paragraph(context *ui.Context, text string, style ui.TextStyle) {
	size, space := style.Size, float32(spaceWidth)
	if size == 0 {
		size = context.Theme.TextSize
	}
	if style.Weight == draw2d.Mono {
		space = monoSpaceWidth
	}
	layout := ui.Layout{Width: ui.Grow(), Gap: size * space, LineGap: ui.NoLineGap, Wrap: true}
	context.Frame(layout, ui.Look{Clip: true}, func() {
		for word := range strings.FieldsSeq(text) {
			context.Text(word, style)
		}
	})
}
