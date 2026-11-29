// Package settings is the reader's settings screen, in place of the sidebar and the file; what it
// shows and changes comes from the window, through Window.
package settings

import (
	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/settings/keymap"
	"github.com/akrck02/coddy/editor/internal/ui/settings/plugincards"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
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

// Window is what the settings show and change; the keys' and the plugins' sections change the
// keymap and the plugins the screen is made with.
type Window interface {
	Look() theme.Look
	Keys() pane.Keys
	// Binding is the window's action of an id, with the chosen profile's keys.
	Binding(id string) shortcut.Binding
	// Appearance is the themes and icon themes to choose from, those chosen, and where a person's own
	// are read from; ChooseTheme and ChooseIconTheme paint the window in another from this frame on
	Appearance() *theme.Appearance
	ChooseTheme(context *ui.Context, chosen theme.Theme)
	ChooseIconTheme(context *ui.Context, icons *theme.IconTheme)
	// DocumentMegabytes is how much memory the files read may keep, ChooseDocumentMegabytes
	// changes it, and DocumentUse is how many are kept and about how many bytes they take
	DocumentMegabytes() int
	ChooseDocumentMegabytes(megabytes int)
	DocumentUse() (documents, bytes int)
}

// New is the settings' screen of a window whose commands run with a keymap, listed by topic by
// sections, and whose plugins are installed.
func New(commands *shortcut.Keymap, sections func() []keymap.Section, installed *plugincards.Installed) Screen {
	return Screen{keys: keymap.NewEditor(commands, sections), plugins: plugincards.NewSection(installed)}
}

// Screen is the settings' screen: whether it shows, and at which section. It is made with New.
type Screen struct {
	Open    bool
	Section Section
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
func (screen *Screen) Build(context *ui.Context, window Window) {
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Fixed(settingsListWidth), Height: ui.Grow(), Padding: ui.Pad(12), Gap: 4}, func() {
		context.Box(ui.Layout{Padding: ui.Padding{Left: 8, Top: 6, Bottom: 10}}, func() {
			context.Text("Settings", ui.TextStyle{Size: context.Theme.TextSize + 4, Weight: draw2d.Bold})
		})
		for _, each := range sections {
			screen.buildSectionButton(context, window, each.section, each.name, each.icon)
		}
	})
	context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Line}, nil)
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, func() {
		screen.buildSectionHead(context, window)
		context.ScrollArea("settings", ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func() {
			context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.Pad(settingsPadding), Gap: 16}, func() {
				switch screen.Section {
				case Keys:
					screen.keys.Build(context, window.Look(), window.Keys())
				case Memory:
					screen.memory.build(context, window)
				case Plugins:
					screen.plugins.Build(context, window.Look(), contentWidth(context))
				default:
					buildAppearance(context, window)
				}
			})
		})
	})
	screen.plugins.BuildSheets(context, window.Look())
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
func (screen *Screen) buildSectionButton(context *ui.Context, window Window, section Section, name, icon string) {
	palette, look := context.Theme, window.Look()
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
func (screen *Screen) buildSectionHead(context *ui.Context, window Window) {
	name := ""
	for _, each := range sections {
		if each.section == screen.Section {
			name = each.name
		}
	}
	context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(controls.BarHeight), Padding: ui.PadXY(controls.BarPadding, 0), AlignY: ui.Center}, func() {
		context.Text(name, ui.TextStyle{Weight: draw2d.Medium})
		context.Spacer()
		controls.ActionButton(context, window.Binding("close-settings"), false)
	})
	context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: context.Theme.Line}, nil)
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
