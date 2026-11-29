// Package plugincards is the plugins section of the settings: a card for each plugin installed,
// by category, the sheet of a plugin's settings and the sheet of what it needs. What it shows and
// changes comes from the window, through Window.
package plugincards

import (
	"strconv"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	ui "github.com/akrck02/go-ui"
)

const (
	// pluginsGap is the room between two cards, across and down, in pixels
	pluginsGap = 16
)

// Window is what the plugins section shows and changes.
type Window interface {
	Look() theme.Look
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

// Section is the plugins section, and what it keeps between frames.
type Section struct {
	// tab is the category shown, an index of pluginCategories: All at first
	tab int
	// width is the width the cards had in the last frame, in pixels
	width float32
	// counts are each category's count, made when the number of plugins changes
	counts kept.Value[int, []string]
	// descriptions are the plugins' descriptions broken into lines, kept from frame to frame
	descriptions map[*plugins.Plugin]*description
	// settingsSheet is the sheet of a plugin's settings, nil while none shows
	settingsSheet *pluginSettings
	// prerequisites is the sheet of what a plugin needs before it works, nil while none shows
	prerequisites *prerequisites
	// restartWaits is true once a plugin's change waits for the next start
	restartWaits bool
}

// SheetOpen tells whether a sheet shows over the section: Esc is then the sheet's.
func (section *Section) SheetOpen() bool {
	return section.settingsSheet != nil || section.prerequisites != nil
}

// BuildSheets are the sheets over the section, when one is open.
func (section *Section) BuildSheets(context *ui.Context, window Window) {
	section.buildPluginSettings(context, window)
	section.buildPrerequisites(context, window)
}

// pluginCategory is a chip of the plugins section, and whether a plugin contributes to it.
type pluginCategory struct {
	name, icon  string
	contributes func(manifest.Contributions) bool
}

// allPlugins is the first chip, which shows every plugin.
var allPlugins = pluginCategory{"All", "layout-grid", func(manifest.Contributions) bool { return true }}

// pluginCategories are the chips of the plugins section, in order, All first.
var pluginCategories = []pluginCategory{
	allPlugins,
	{"Languages", "code", func(added manifest.Contributions) bool { return added.LanguageServer != nil }},
	{"Version control", "git-branch", func(added manifest.Contributions) bool { return added.VersionControl != nil }},
	{"Review", "git-pull-request", func(added manifest.Contributions) bool { return added.ReviewSource != nil }},
	{"Actions", "zap", func(added manifest.Contributions) bool { return len(added.Actions) > 0 }},
	{"Modes", "layout-panel-left", func(added manifest.Contributions) bool { return added.Mode != nil }},
}

// Build is the plugins section: its header, the category chips and a grid of cards as wide as
// width, 0 while it is not known yet.
func (section *Section) Build(context *ui.Context, window Window, width float32) {
	installed := window.Plugins()
	counts := section.countPlugins(installed)
	buildPluginsHeader(context, window)
	if section.restartWaits {
		buildRestartBanner(context, window)
	}
	section.buildPluginChips(context, window, counts)
	category := pluginCategories[section.tab]
	columns := section.fitColumns(context, width)
	cardWidth := cardWidthOf(section.width, columns)
	context.Box(ui.Layout{Width: ui.Grow(), Gap: pluginsGap, Columns: columns}, func() {
		for _, plugin := range installed {
			if category.contributes(plugin.Contributes) || contributesNothing(plugin.Contributes) {
				section.buildPlugin(context, window, plugin, cardWidth)
			}
		}
	})
	if counts[section.tab] == "0" {
		context.Text("No plugin installed adds to this yet.", ui.TextStyle{Color: context.Theme.InkSoft})
	}
}

// buildPluginsHeader is what plugins are, and a button that opens the folder they are read from.
func buildPluginsHeader(context *ui.Context, window Window) {
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 12, AlignY: ui.Center}, func() {
		context.Text("Plugins teach Coddy new languages, version controls and tools. Each is on until you turn it off.",
			ui.TextStyle{Color: context.Theme.InkSoft})
		context.Spacer()
		if context.ToolButton("folder-open", "Open folder", "Open the folder plugins are installed in", false) {
			window.OpenPluginsFolder()
		}
	})
}

// buildRestartBanner says that a plugin turned on or off joins at the next start, with a restart button.
func buildRestartBanner(context *ui.Context, window Window) {
	palette := context.Theme
	banner := ui.Look{Fill: palette.Primary.WithAlpha(0.1), Border: palette.Primary.WithAlpha(0.25), BorderWidth: 1, Radius: 8}
	context.Frame(ui.Layout{Width: ui.Grow(), Padding: ui.PadXY(12, 10), Gap: 10, AlignY: ui.Center}, banner, func() {
		context.IconSized("rotate-cw", 15, palette.Primary)
		context.Text("Language servers, version controls and modes follow at the next start.", ui.TextStyle{Color: palette.Ink})
		context.Spacer()
		if context.PrimaryIconButton("rotate-cw", "Restart") {
			window.Restart()
		}
	})
}

// contributesNothing tells whether a plugin adds nothing, as one whose manifest could not be read;
// it shows in every category, so its state is seen.
func contributesNothing(added manifest.Contributions) bool {
	for _, category := range pluginCategories[1:] {
		if category.contributes(added) {
			return false
		}
	}
	return true
}

// countPlugins are the plugins of each category, counted again only when the plugins listed change.
func (section *Section) countPlugins(installed []*plugins.Plugin) []string {
	return section.counts.Of(len(installed), func(int) []string {
		counts := make([]string, len(pluginCategories))
		for index, category := range pluginCategories {
			count := 0
			for _, plugin := range installed {
				if category.contributes(plugin.Contributes) || contributesNothing(plugin.Contributes) {
					count++
				}
			}
			counts[index] = strconv.Itoa(count)
		}
		return counts
	})
}

// buildPluginChips is the row of the categories' chips, with how many plugins each holds.
func (section *Section) buildPluginChips(context *ui.Context, window Window, counts []string) {
	context.Push("plugin chips")
	defer context.Pop()
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 8, Wrap: true}, func() {
		for index, category := range pluginCategories {
			if controls.TabChip(context, window.Look(), category.icon, category.name, counts[index], index == section.tab) {
				section.tab = index
			}
		}
	})
}
