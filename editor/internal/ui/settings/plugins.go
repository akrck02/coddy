package settings

import (
	"strconv"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	ui "github.com/akrck02/go-ui"
)

const (
	// chipHeight is the height of a category's chip, in pixels
	chipHeight = 32
	// chipIconSize is the size of a chip's icon, in pixels
	chipIconSize = 15
	// pluginsGap is the room between two cards, across and down, in pixels
	pluginsGap = 16
)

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

// buildPlugins is the plugins section: its header, the category chips and a grid of cards.
func (screen *Screen) buildPlugins(context *ui.Context, window Window) {
	installed := window.Plugins()
	counts := screen.countPlugins(installed)
	buildPluginsHeader(context, window)
	if screen.restartWaits {
		buildRestartBanner(context, window)
	}
	screen.buildPluginChips(context, window, counts)
	category := pluginCategories[screen.pluginTab]
	columns := screen.fitColumns(context)
	cardWidth := cardWidthOf(screen.pluginsWidth, columns)
	context.Box(ui.Layout{Width: ui.Grow(), Gap: pluginsGap, Columns: columns}, func() {
		for _, plugin := range installed {
			if category.contributes(plugin.Contributes) || contributesNothing(plugin.Contributes) {
				screen.buildPlugin(context, window, plugin, cardWidth)
			}
		}
	})
	if counts[screen.pluginTab] == "0" {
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
func (screen *Screen) countPlugins(installed []*plugins.Plugin) []string {
	return screen.pluginCounts.Of(len(installed), func(int) []string {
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
func (screen *Screen) buildPluginChips(context *ui.Context, window Window, counts []string) {
	context.Push("plugin chips")
	defer context.Pop()
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 8, Wrap: true}, func() {
		for index, category := range pluginCategories {
			if buildTabChip(context, window.Look(), category.icon, category.name, counts[index], index == screen.pluginTab) {
				screen.pluginTab = index
			}
		}
	})
}
