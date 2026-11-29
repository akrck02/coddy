// Package settings is the reader's settings screen, in place of the sidebar and the file; what it
// shows and changes comes from the window, through Window.
package settings

import (
	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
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

// Window is what the settings show and change.
type Window interface {
	// Binding is the window's action of an id, with the chosen profile's keys.
	Binding(id string) shortcut.Binding
	Look() theme.Look
	Keys() pane.Keys
	// Themes are the colour themes to choose from, ThemeName the one painting the window, and
	// ThemesFolder where a person's own are read from
	Themes() []theme.Theme
	ThemeName() string
	ChooseTheme(context *ui.Context, chosen theme.Theme)
	ThemesFolder() string
	// IconThemes are the icon themes to choose from, IconTheme the one drawing the files (nil for
	// Lucide's), and IconPictures an icon theme's pictures, kept across frames
	IconThemes() []theme.IconTheme
	IconTheme() *theme.IconTheme
	ChooseIconTheme(context *ui.Context, icons *theme.IconTheme)
	IconPictures(icons *theme.IconTheme) *theme.Pictures
	IconThemesFolder() string
	// KeySections are the actions and their keys, a section for each topic
	KeySections() []KeySection
	// KeyProfiles are the names of the profiles of keys, Coddy's own first; KeyProfile is the one
	// chosen, and ChooseKeyProfile chooses another
	KeyProfiles() []string
	KeyProfile() string
	ChooseKeyProfile(name string)
	// NewKeyProfile makes a profile, a copy of the one chosen, and chooses it; RenameKeyProfile
	// and RemoveKeyProfile rename and delete the one chosen
	NewKeyProfile(name string) error
	RenameKeyProfile(name string) error
	RemoveKeyProfile() error
	// KeyConflict describes the action the keys already run where the action of id works, "" for
	// none; SetKey makes them id's key at slot, taking them from the other; ResetKeys gives Coddy's back
	KeyConflict(id string, press shortcut.Press) string
	SetKey(id string, slot int, press shortcut.Press) error
	ResetKeys(id string) error
	// DocumentMegabytes is how much memory the files read may keep, ChooseDocumentMegabytes
	// changes it, and DocumentUse is how many are kept and about how many bytes they take
	DocumentMegabytes() int
	ChooseDocumentMegabytes(megabytes int)
	DocumentUse() (documents, bytes int)
	// Plugins are the plugins installed; InstallMissing installs the programs one misses, in the
	// background, and PluginPictures keep their badges' pictures across frames
	Plugins() []*plugins.Plugin
	PluginPictures() *theme.Pictures
	TurnPlugin(plugin *plugins.Plugin, on bool)
	// ChoosePluginSetting sets one of a plugin's settings, saved at once, and tells what failed
	ChoosePluginSetting(plugin *plugins.Plugin, id string, value any) error
	InstallMissing(plugin *plugins.Plugin)
	// Restart closes the window and starts Coddy again, so plugins turned on or off take part
	Restart()
	OpenPluginsFolder()
}

// Screen is the settings' screen: whether it shows, and at which section.
type Screen struct {
	Open    bool
	Section Section
	// useWords, budgetName and budgetFiles are the memory section's words, made when they change
	useWords    kept.Words[documentUse]
	budgetName  kept.Words[int]
	budgetFiles kept.Words[int]
	// slidTo is the budget, in megabytes, the slider is being dragged to; 0 while it is not moved
	slidTo int
	// pluginTab is the plugins' category shown, an index of pluginCategories: All at first
	pluginTab int
	// pluginsWidth is the width the cards of plugins had in the last frame, in pixels
	pluginsWidth float32
	// pluginCounts are each category's count, made when the number of plugins changes
	pluginCounts kept.Value[int, []string]
	// descriptions are the plugins' descriptions broken into lines, kept from frame to frame
	descriptions map[*plugins.Plugin]*description
	// pluginSettings is the sheet of a plugin's settings, nil while none shows
	pluginSettings *pluginSettings
	// prerequisites is the sheet of what a plugin needs before it works, nil while none shows
	prerequisites *prerequisites
	// keys is what the keys section keeps between frames
	keys keysEditor
	// restartWaits is true once a plugin's change waits for the next start
	restartWaits bool
}

const (
	settingsListWidth = 220 // pixels
	settingsPadding   = 28  // pixels, around the section shown
)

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
					screen.buildKeys(context, window)
				case Memory:
					screen.buildMemory(context, window)
				case Plugins:
					screen.buildPlugins(context, window)
				default:
					buildAppearance(context, window)
				}
			})
		})
	})
	screen.buildPluginSettings(context, window)
	screen.buildPrerequisites(context, window)
	screen.buildNaming(context, window)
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
			return screen.Open && screen.pluginSettings == nil && screen.prerequisites == nil &&
				screen.keys.recording == "" && screen.keys.naming == notNaming
		}, Do: func() { screen.Open = false }}, Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers()}}}
}
