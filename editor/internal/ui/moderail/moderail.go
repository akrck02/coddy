// Package moderail is the strip on the far left that chooses the mode, one button each; the
// window puts its own buttons at its foot.
package moderail

import (
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	ui "github.com/akrck02/go-ui"
)

const (
	// Width is the rail's width, in pixels.
	Width = 48
	// buttonSize is a mode's button, square, in pixels
	buttonSize = 36
	// iconSize is a mode's icon, in pixels
	iconSize = 20
)

// Layout is the rail's box: as wide as the rail, as tall as the window, its buttons in a column.
var Layout = ui.Layout{Direction: ui.Vertical, Width: ui.Fixed(Width), Height: ui.Grow(), Padding: ui.PadXY(0, 10), Gap: 6, AlignX: ui.Center}

// BuildButtons draws a button for each mode, inside the rail's Layout, the chosen one marked (nil
// marks none); it tells the mode clicked.
func BuildButtons(context *ui.Context, look theme.Look, modes []mode.Mode, chosen mode.Mode) (clicked mode.Mode, found bool) {
	for _, each := range modes {
		if buildButton(context, look, each, each == chosen) {
			clicked, found = each, true
		}
	}
	return clicked, found
}

// buildButton is a mode's button, filled while it is chosen; it tells whether it was clicked.
func buildButton(context *ui.Context, look theme.Look, shown mode.Mode, chosen bool) bool {
	palette := context.Theme
	ink, normal := palette.InkQuiet, ui.Look{Radius: 8}
	if chosen {
		ink, normal = palette.Ink, ui.Look{Fill: look.Chosen, Radius: 8}
	}
	hovered := normal
	if !chosen {
		hovered.Fill = look.Hover
	}
	layout := ui.Layout{Width: ui.Fixed(buttonSize), Height: ui.Fixed(buttonSize), AlignX: ui.Center, AlignY: ui.Center}
	clicked := context.Clickable(shown.Description(), layout, ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}, func() {
		context.IconSized(shown.Icon(), iconSize, ink)
	})
	context.Tooltip(shown.Description())
	return clicked
}
