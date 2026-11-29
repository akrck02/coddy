// Package notes draws the cards that appear where the pointer rests: what a server says of a name,
// and why a project is left out of the servers. The window decides when one shows; a card only
// draws what it is given, kept inside the window.
package notes

import (
	"github.com/akrck02/coddy/editor/internal/ui/linewrap"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

const (
	// hoverLineLimit is how many lines a hover card shows before an ellipsis
	hoverLineLimit = 14
	hoverWidth     = 520 // pixels
	// hoverPaddingX and hoverPaddingY are the room around the card's text, in pixels: more above
	// and below than a line's own air, so the first and last lines do not touch the edge
	hoverPaddingX = 12
	hoverPaddingY = 14
	// hoverLineHeight is how tall each line of the card is, its gap included, in pixels
	hoverLineHeight = 20
	// leftOutWidth is the width of the note that says why a project is left out, in pixels
	leftOutWidth = 320
	// edge is the least room kept between a card and the window's edge, in pixels
	edge = 8
	// belowPointer is how far under the pointer a card starts, in pixels
	belowPointer = 20
)

// BuildHover shows a hover card under the pointer, its long lines wrapped to its width.
func BuildHover(context *ui.Context, look theme.Look, card navigation.HoverCard) {
	if !card.Resting {
		return
	}
	width, height := context.Size()
	cardWidth := min(hoverWidth, width-2*edge)
	size := context.Theme.SmallTextSize + 1
	lines := limitLines(linewrap.Lines(navigation.HoverLines(card.Text), cardWidth-2*hoverPaddingX, measurer(context, size)))
	if len(lines) == 0 {
		return
	}
	tall := float32(len(lines))*hoverLineHeight + 2*hoverPaddingY
	left, top := placeCard(card.X, card.Y, cardWidth, tall, width, height)
	options := ui.LayerOptions{AlignX: ui.Start, AlignY: ui.Start, Padding: ui.Padding{Left: left, Top: top}, Width: ui.Fixed(cardWidth)}
	context.Overlay("hover", options, func() {
		context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.PadXY(hoverPaddingX, hoverPaddingY), Gap: 2}, cardLook(context, look), func() {
			for _, line := range lines {
				context.Text(line, ui.TextStyle{Size: size, Color: context.Theme.Ink})
			}
		})
	})
}

// BuildLeftOut says, beside the pointer, why a project is left out of the servers.
func BuildLeftOut(context *ui.Context, look theme.Look, why string) {
	x, y := context.Pointer()
	palette := context.Theme
	size := palette.SmallTextSize + 1
	lines := linewrap.Lines([]string{why}, leftOutWidth-24, measurer(context, size))
	width, _ := context.Size()
	options := ui.LayerOptions{AlignX: ui.Start, AlignY: ui.Start, Width: ui.Fixed(leftOutWidth),
		Padding: ui.Padding{Left: max(min(x+edge, width-leftOutWidth-edge), edge), Top: y + 18}}
	context.Overlay("left out", options, func() {
		context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.PadXY(12, 10), Gap: 2}, cardLook(context, look), func() {
			context.Text("Text only for the Java and Kotlin servers", ui.TextStyle{Size: size, Weight: draw2d.Medium})
			for _, line := range lines {
				context.Text(line, ui.TextStyle{Size: size, Color: palette.InkSoft})
			}
		})
	})
}

// cardLook is how every card is painted: the surface, ringed in the chosen colour, shadowed.
func cardLook(context *ui.Context, look theme.Look) ui.Look {
	return ui.Look{Fill: context.Theme.Surface, Border: look.Chosen, BorderWidth: 1, Radius: 8, Shadow: true}
}

// measurer is how wide a text is at a size, to wrap a card's lines.
func measurer(context *ui.Context, size float32) func(string) float32 {
	return func(text string) float32 { return context.Measurer().MeasureText(text, size, draw2d.Regular, 1).Width }
}

// placeCard is where a card of a size starts under the pointer, kept inside the window: above the
// pointer when there is no room under it.
func placeCard(pointerX, pointerY, cardWidth, tall, width, height float32) (left, top float32) {
	left = max(min(pointerX+edge, width-cardWidth-edge), edge)
	top = pointerY + belowPointer
	if top+tall > height-edge {
		top = max(pointerY-tall-edge, edge)
	}
	return left, top
}

// limitLines keeps a card's first lines, an ellipsis after them when there were more.
func limitLines(lines []string) []string {
	if len(lines) > hoverLineLimit {
		return append(lines[:hoverLineLimit], "…")
	}
	return lines
}
