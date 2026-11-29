package settings

import (
	"strings"

	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// buildNote is a small note under a part of the settings; a word too long for a line ends in "…".
func buildNote(context *ui.Context, note string) {
	style := ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkSoft}
	space := context.Measurer().MeasureText(" ", style.Size, style.Weight, 0).Width
	context.Frame(ui.Layout{Width: ui.Grow(), Gap: space, Wrap: true}, ui.Look{Clip: true}, func() {
		for _, word := range strings.Fields(note) {
			context.Text(word, style)
		}
	})
}

// buildWrapped draws words as a paragraph wrapped to its box's width, as go-ui draws each text on
// one line.
func buildWrapped(context *ui.Context, words []string, style ui.TextStyle) {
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

// splitInTwoLines breaks a text between words into two lines that fit a width, the second ending
// in an ellipsis when it is longer still; a first word too wide is left whole.
func splitInTwoLines(text string, width float32, measure func(string) float32) (first, second string) {
	words := strings.Fields(text)
	taken := 1
	for taken < len(words) && measure(strings.Join(words[:taken+1], " ")) <= width {
		taken++
	}
	first = strings.Join(words[:min(taken, len(words))], " ")
	if taken >= len(words) {
		return first, ""
	}
	second = strings.Join(words[taken:], " ")
	if measure(second) <= width {
		return first, second
	}
	rest := words[taken:]
	for count := len(rest) - 1; count > 0; count-- {
		shortened := strings.TrimRight(strings.Join(rest[:count], " "), ",;:.") + "…"
		if measure(shortened) <= width {
			return first, shortened
		}
	}
	return first, "…"
}
