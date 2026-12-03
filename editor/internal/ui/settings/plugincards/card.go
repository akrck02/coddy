package plugincards

import (
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

const (
	// cardNarrowest is the narrowest a plugin's card gets, in pixels
	cardNarrowest = 300
	// cardPadding is the room inside a card, in pixels
	cardPadding = 16
	// badgeSize is the side of a plugin's badge, in pixels
	badgeSize = 40
	// badgeRadius rounds the corners of a badge, in pixels
	badgeRadius = 10
	// badgeIconSize is the size of a Lucide icon inside its badge, in pixels
	badgeIconSize = 20
	// warningIconSize is the size of the icon that warns of what a plugin needs, in pixels
	warningIconSize = 16
	// verifiedIconSize is the size of the check beside a verified plugin's name, in pixels
	verifiedIconSize = 15
	// pictureDensity is a badge picture's pixels per layout pixel, sharp on a double-density screen
	pictureDensity = 2
	// workingDotSize is the side of the dot at a working card's top right corner, in pixels
	workingDotSize = 8
	// restingAlpha is how opaque a resting card's description is, from 0 to 1
	restingAlpha = 0.6
)

// initialInk is the colour of the initial on an automatic badge.
var initialInk = draw2d.Color{1, 1, 1, 1}

// pluginColumns is how many cards fit side by side in a width, one at least.
func pluginColumns(width float32) int {
	return max(1, int((width+pluginsGap)/(cardNarrowest+pluginsGap)))
}

// cardWidthOf is the width of each card when a width holds a number of columns.
func cardWidthOf(width float32, columns int) float32 {
	return (width - pluginsGap*float32(columns-1)) / float32(columns)
}

// fitColumns is how many columns the grid takes in a width; one, and another frame asked for,
// before the width is known (0).
func (section *Section) fitColumns(context *ui.Context, width float32) int {
	if width == 0 {
		context.RequestFrame(0)
		return 1
	}
	section.width = width
	return pluginColumns(section.width)
}

// buildPlugin is one plugin's card; the whole card is its power switch, and a working one shows a
// dot of colour at its top right.
func (section *Section) buildPlugin(context *ui.Context, look theme.Look, plugin *plugins.Plugin, cardWidth float32) {
	palette := context.Theme
	context.Push(plugin.Name)
	defer context.Pop()
	card := ui.Look{Fill: look.Editor, Border: palette.Line, BorderWidth: 1, Radius: 12}
	ink := palette.Ink
	if !plugin.Ready() {
		// no fill of its own, since a theme's greys may be lighter or darker than its cards
		card.Fill, ink = draw2d.Color{}, palette.InkSoft
	}
	layout := ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), Padding: ui.Pad(cardPadding), Gap: 12}
	content := func() {
		section.buildPluginTitle(context, look, plugin, ink)
		section.buildDescription(context, plugin, cardWidth-2*cardPadding, !plugin.Ready())
		context.Spacer()
		section.buildPluginBar(context, plugin)
	}
	if len(plugin.Missing) > 0 {
		// off until what it needs is installed: a click would change nothing
		context.Frame(layout, card, content)
		return
	}
	hovered := card
	hovered.Border = palette.Primary
	if context.Clickable(powerWords(plugin.On), layout, ui.Looks{Normal: card, Hovered: hovered, Pressed: hovered}, content) {
		plugin.Turn(!plugin.On)
		section.restartWaits = section.restartWaits || plugin.NeedsRestart()
	}
}

// buildPluginTitle is the top of a card: the badge, the name, and the subtitle under it.
func (section *Section) buildPluginTitle(context *ui.Context, look theme.Look, plugin *plugins.Plugin, ink draw2d.Color) {
	palette := context.Theme
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 12, AlignY: ui.Center}, func() {
		section.buildBadge(context, section.installed.badges[plugin])
		context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 4}, func() {
			context.Box(ui.Layout{Gap: 8, AlignY: ui.Center}, func() {
				context.Text(plugin.Name, ui.TextStyle{Size: palette.TextSize + 1, Weight: draw2d.Bold, Color: ink})
				if plugin.Verified() {
					context.IconSized("badge-check", verifiedIconSize, palette.Primary)
				}
			})
			buildPluginSubtitle(context, plugin)
		})
		if plugin.Ready() {
			buildWorkingDot(context, look)
		}
	})
}

// buildWorkingDot is the dot of a working plugin, in the theme's colour for what was added.
func buildWorkingDot(context *ui.Context, look theme.Look) {
	context.Box(ui.Layout{Direction: ui.Vertical, Height: ui.Fixed(badgeSize)}, func() {
		dot := ui.Layout{Width: ui.Fixed(workingDotSize), Height: ui.Fixed(workingDotSize)}
		context.Frame(dot, ui.Look{Fill: look.Created, Radius: workingDotSize / 2}, func() {})
	})
}

// buildBadge is the picture that stands for a plugin: its own file, its Lucide icon on a wash of
// its colour, or its initial on its colour.
func (section *Section) buildBadge(context *ui.Context, badge badge) {
	square := ui.Layout{Width: ui.Fixed(badgeSize), Height: ui.Fixed(badgeSize), AlignX: ui.Center, AlignY: ui.Center}
	if badge.Source != nil {
		if picture := section.installed.Pictures.SourcePicture(badge.Initial+"builtin", badge.Source, badgeSize*pictureDensity); picture != nil {
			context.Image(picture, square, badgeRadius)
			return
		}
	}
	if badge.File != "" {
		if picture := section.installed.Pictures.Picture(badge.File, badgeSize*pictureDensity); picture != nil {
			context.Image(picture, square, badgeRadius)
			return
		}
	}
	if badge.Icon != "" {
		context.Frame(square, ui.Look{Fill: badge.Colour.WithAlpha(0.16), Radius: badgeRadius}, func() {
			context.IconSized(badge.Icon, badgeIconSize, badge.Colour)
		})
		return
	}
	context.Frame(square, ui.Look{Fill: badge.Colour, Radius: badgeRadius}, func() {
		context.Text(badge.Initial, ui.TextStyle{Size: 19, Weight: draw2d.Bold, Color: initialInk})
	})
}

// buildPluginSubtitle is the line under a plugin's name, each part a text of its own so that
// nothing is joined in a frame.
func buildPluginSubtitle(context *ui.Context, plugin *plugins.Plugin) {
	quiet := ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkSoft}
	context.Box(ui.Layout{Gap: 6, AlignY: ui.Center}, func() {
		separate := false
		for _, part := range [...]string{plugin.Author, plugin.Version, builtInWords(plugin)} {
			if part == "" {
				continue
			}
			if separate {
				context.Text("·", quiet)
			}
			context.Text(part, quiet)
			separate = true
		}
	})
}

// builtInWords say that a plugin is compiled into Coddy, "" for one installed.
func builtInWords(plugin *plugins.Plugin) string {
	if plugin.BuiltIn {
		return "built in"
	}
	return ""
}

// buildPluginBar is the bottom of a card: the install button, a warning icon and the settings
// gear, each when it applies.
func (section *Section) buildPluginBar(context *ui.Context, plugin *plugins.Plugin) {
	palette := context.Theme
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 2, AlignY: ui.Center}, func() {
		context.Spacer()
		switch {
		case plugin.Installing:
			context.Text("Installing…", ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft})
		case plugin.Installable():
			if context.ToolButton("download", "", "Install what it needs", false) {
				section.installed.installMissing(plugin)
			}
		}
		if plugin.Warning != "" && buildWarning(context, plugin.Warning) && len(plugin.Missing) > 0 {
			section.openPrerequisites(plugin)
		}
		if len(plugin.Settings) > 0 && context.ToolButton("settings", "", "Settings", false) {
			section.openSettings(plugin)
		}
	})
}

// powerWords say what a click on a card does: turn the plugin off when it is on, on when off.
func powerWords(on bool) string {
	if on {
		return "On: click to turn it off"
	}
	return "Off: click to turn it on"
}

// buildWarning is an amber icon whose note says what needs attention; it tells whether it was clicked.
func buildWarning(context *ui.Context, warning string) bool {
	normal := ui.Look{Radius: 6}
	hovered := ui.Look{Fill: context.Theme.Sunken, Radius: 6}
	layout := ui.Layout{Width: ui.Fixed(30), Height: ui.Fixed(28), AlignX: ui.Center, AlignY: ui.Center}
	clicked := context.Clickable("##warning", layout, ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}, func() {
		context.IconSized("triangle-alert", warningIconSize, controls.WarningInk)
	})
	context.Tooltip(warning)
	return clicked
}

// description is a plugin's description broken into the two lines a card shows, kept until the
// description or the card's width change: breaking it measures every word.
type description struct {
	text          string
	width         float32
	first, second string
}

// buildDescription is a plugin's description, in two lines at most, faded when its card rests.
func (section *Section) buildDescription(context *ui.Context, plugin *plugins.Plugin, width float32, resting bool) {
	if plugin.Description == "" {
		return
	}
	if section.descriptions == nil {
		section.descriptions = map[*plugins.Plugin]*description{}
	}
	kept := section.descriptions[plugin]
	if kept == nil || kept.text != plugin.Description || kept.width != width {
		size := context.Theme.TextSize
		measure := func(words string) float32 {
			return context.Measurer().MeasureText(words, size, draw2d.Regular, 1).Width
		}
		kept = &description{text: plugin.Description, width: width}
		kept.first, kept.second = splitInTwoLines(plugin.Description, width, measure)
		section.descriptions[plugin] = kept
	}
	style := ui.TextStyle{Color: context.Theme.InkSoft}
	if resting {
		style.Color[3] *= restingAlpha
	}
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 2}, func() {
		context.Text(kept.first, style)
		if kept.second != "" {
			context.Text(kept.second, style)
		}
	})
}
