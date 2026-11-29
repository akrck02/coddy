// Package settings is the reader's settings screen, in place of the sidebar and the file; what it
// shows and changes are the window's models, keymap and plugins, given to New.
package settings

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/settings/keymap"
	"github.com/akrck02/coddy/editor/internal/ui/settings/plugincards"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Section is one part of the settings, listed on the left of their screen.
type Section int

const (
	Appearance Section = iota // the themes and the icon themes
	Memory                    // how much memory the files read may keep
	Keys                      // every command with its keys
	Plugins                   // the plugins installed, each turned on or off
)

// sections are the settings' parts in the order they are listed.
var sections = []struct {
	section    Section
	name, icon string
}{
	{Appearance, "Appearance", "palette"},
	{Memory, "Memory", "memory-stick"},
	{Keys, "Keys", "keyboard"},
	{Plugins, "Plugins", "puzzle"},
}

// New is the settings' screen of a window: its models, the keymap its commands run with, listed by
// topic by sections, and the plugins installed.
func New(models pane.Models, commands *shortcut.Keymap, sections func() []keymap.Section, installed *plugincards.Installed) Screen {
	return Screen{models: models, commands: commands, keys: keymap.NewEditor(commands, sections), plugins: plugincards.NewSection(installed)}
}

// Screen is the settings' screen: whether it shows, and at which section. It is made with New.
type Screen struct {
	Open    bool
	Section Section
	// models are the window's workspace, appearance and keys, which the sections read and change
	models pane.Models
	// commands are the window's commands, for the button that closes the settings
	commands *shortcut.Keymap
	// memory is the memory section
	memory memory
	// plugins is the plugins section
	plugins plugincards.Section
	// keys is the keys section
	keys keymap.Editor
}

const (
	settingsListWidth = 220 // pixels
	settingsPadding   = 28  // pixels, around the section shown
)

// Recording tells whether the keys section waits for the keys of an action: the window then runs
// none of its commands, so the keys pressed are recorded, not run.
func (screen *Screen) Recording() bool { return screen.Open && screen.keys.Recording() }

// Toggle opens the settings at a section, or closes them when they show it already.
func (screen *Screen) Toggle(section Section) {
	if screen.Open && screen.Section == section {
		screen.Open = false
		return
	}
	screen.Open, screen.Section = true, section
}

// Build is the settings' screen, in place of the sidebar and the viewer.
func (screen *Screen) Build(context *ui.Context) {
	models := screen.models
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Fixed(settingsListWidth), Height: ui.Grow(), Padding: ui.Pad(12), Gap: 4}, func() {
		context.Box(ui.Layout{Padding: ui.Padding{Left: 8, Top: 6, Bottom: 10}}, func() {
			context.Text("Settings", ui.TextStyle{Size: context.Theme.TextSize + 4, Weight: draw2d.Bold})
		})
		for _, each := range sections {
			screen.buildSectionButton(context, each.section, each.name, each.icon)
		}
	})
	context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Line}, nil)
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, func() {
		screen.buildSectionHead(context)
		context.ScrollArea("settings", ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func() {
			context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.Pad(settingsPadding), Gap: 16}, func() {
				switch screen.Section {
				case Keys:
					screen.keys.Build(context, models.Appearance.Look(), (*models.Keys))
				case Memory:
					screen.memory.build(context, models)
				case Plugins:
					screen.plugins.Build(context, models.Appearance.Look(), contentWidth(context))
				default:
					buildAppearance(context, models)
				}
			})
		})
	})
	screen.plugins.BuildSheets(context, models.Appearance.Look())
	screen.keys.BuildNaming(context)
}

// contentWidth is the width inside the section shown, from the last frame; 0 before there is one.
func contentWidth(context *ui.Context) float32 {
	area, found := context.Area("settings")
	if !found {
		return 0
	}
	return area.Width - 2*settingsPadding
}

// buildSectionButton is a section in the list: its icon and name, filled while it is shown.
func (screen *Screen) buildSectionButton(context *ui.Context, section Section, name, icon string) {
	palette, look := context.Theme, screen.models.Appearance.Look()
	chosen := screen.Section == section
	ink, normal := palette.InkSoft, ui.Look{Radius: 6}
	if chosen {
		ink, normal = palette.Ink, ui.Look{Fill: look.Chosen, Radius: 6}
	}
	hovered := normal
	if !chosen {
		hovered.Fill = look.Hover
	}
	layout := ui.Layout{Width: ui.Grow(), Height: ui.Fixed(34), Padding: ui.PadXY(10, 0), Gap: 10, AlignY: ui.Center}
	if context.Clickable(name, layout, ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}, func() {
		context.IconSized(icon, 16, ink)
		context.Text(name, ui.TextStyle{Color: ink})
	}) {
		screen.Section = section
	}
}

// buildSectionHead is the bar over the section shown: its name and the close button.
func (screen *Screen) buildSectionHead(context *ui.Context) {
	name := ""
	for _, each := range sections {
		if each.section == screen.Section {
			name = each.name
		}
	}
	context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(pane.BarHeight), Padding: ui.PadXY(pane.BarPadding, 0), AlignY: ui.Center}, func() {
		context.Text(name, ui.TextStyle{Weight: draw2d.Medium})
		context.Spacer()
		controls.ActionButton(context, screen.closeBinding(), false)
	})
	context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: context.Theme.Line}, nil)
}

// closeBinding is the action that closes the settings, with the profile's keys.
func (screen *Screen) closeBinding() shortcut.Binding {
	command, _ := screen.commands.Command("close-settings") // the window's TestEveryCommandHasAnIdOfItsOwn lists it
	return command.Binding
}

// Bindings are the settings' keys: Esc closes them, unless a sheet is over them or a key is being
// recorded, which Esc closes or cancels first.
func (screen *Screen) Bindings() []shortcut.Binding {
	return []shortcut.Binding{{Action: action.Action{ID: "close-settings", Icon: "x", Description: "Close the settings",
		Applies: func() bool {
			return screen.Open && !screen.plugins.SheetOpen() &&
				!screen.keys.Recording() && !screen.keys.Naming()
		}, Do: func() { screen.Open = false }}, Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers()}}}
}

// note is a small note under a part of a screen; a word too long for a line ends in "…".
func note(context *ui.Context, note string) {
	style := ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkSoft}
	space := context.Measurer().MeasureText(" ", style.Size, style.Weight, 0).Width
	context.Frame(ui.Layout{Width: ui.Grow(), Gap: space, Wrap: true}, ui.Look{Clip: true}, func() {
		for _, word := range strings.Fields(note) {
			context.Text(word, style)
		}
	})
}
