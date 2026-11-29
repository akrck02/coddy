package settings

import (
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// buildTabChip is a chip that chooses what a section shows; it tells whether it was clicked.
func buildTabChip(context *ui.Context, look theme.Look, icon, name, count string, chosen bool) bool {
	palette := context.Theme
	ink, countInk := palette.InkSoft, palette.InkQuiet
	normal := ui.Look{Border: palette.Line, BorderWidth: 1, Radius: chipHeight / 2}
	hovered := ui.Look{Fill: look.Hover, Border: palette.ControlLine, BorderWidth: 1, Radius: chipHeight / 2}
	if chosen {
		ink, countInk = palette.Primary, palette.Primary
		normal = ui.Look{Fill: palette.Primary.WithAlpha(0.14), Border: palette.Primary.WithAlpha(0.35), BorderWidth: 1, Radius: chipHeight / 2}
		hovered = normal
	}
	layout := ui.Layout{Height: ui.Fixed(chipHeight), Padding: ui.PadXY(14, 0), Gap: 8, AlignY: ui.Center}
	clicked := context.Clickable(name, layout, ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}, func() {
		context.IconSized(icon, chipIconSize, ink)
		context.Text(name, ui.TextStyle{Weight: draw2d.Medium, Color: ink})
		context.Text(count, ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Medium, Color: countInk})
	})
	context.Describe(ui.Description{Role: ui.TabRole, Label: name, Selected: chosen})
	return clicked
}

// buildTag is a small word on a wash of its colour: a state beside a name.
func buildTag(context *ui.Context, word string, colour draw2d.Color) {
	context.Frame(ui.Layout{Padding: ui.PadXY(8, 2)}, ui.Look{Fill: colour.WithAlpha(0.15), Radius: 10}, func() {
		context.Text(word, ui.TextStyle{Size: context.Theme.SmallTextSize, Weight: draw2d.Medium, Color: colour})
	})
}

// warningInk is the soft amber of the icon that warns of a plugin. It is Coddy's own, not the
// theme's: themes give their Warning colour to modified files, blue in some.
var warningInk = draw2d.Color{0.85, 0.6, 0.15, 1}
