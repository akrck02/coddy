package controls

import (
	"strings"

	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Note is a small note under a part of a screen; a word too long for a line ends in "…".
func Note(context *ui.Context, note string) {
	style := ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkSoft}
	space := context.Measurer().MeasureText(" ", style.Size, style.Weight, 0).Width
	context.Frame(ui.Layout{Width: ui.Grow(), Gap: space, Wrap: true}, ui.Look{Clip: true}, func() {
		for _, word := range strings.Fields(note) {
			context.Text(word, style)
		}
	})
}

// spaceWidth and monoSpaceWidth are how wide a space is, in ems, in a proportional and a code font
const (
	spaceWidth     = 0.28
	monoSpaceWidth = 0.6
)

// Wrapped draws words as a paragraph wrapped to its box's width, as go-ui draws each text on
// one line.
func Wrapped(context *ui.Context, words []string, style ui.TextStyle) {
	size, space := style.Size, float32(spaceWidth)
	if size == 0 {
		size = context.Theme.TextSize
	}
	if style.Weight == draw2d.Mono {
		space = monoSpaceWidth
	}
	context.Box(ui.Layout{Width: ui.Grow(), Gap: size * space, LineGap: ui.NoLineGap, Wrap: true}, func() {
		for _, word := range words {
			context.Text(word, style)
		}
	})
}
