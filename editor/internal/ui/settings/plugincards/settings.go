package plugincards

import (
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// pluginSettingsWidth is the width of the sheet of a plugin's settings, in pixels: room for a URL
const pluginSettingsWidth = 480

// pluginSettings is the sheet of one plugin's settings while it shows, its fields by setting id.
type pluginSettings struct {
	plugin    *plugins.Plugin
	installed *Installed
	title     string
	// drafts are the texts typed in the text and secret fields, saved as each field is left
	drafts map[string]string
	// choices are the index chosen of each choice
	choices map[string]int
	// descriptions are each setting's description split into words once, to wrap to the sheet
	descriptions map[string][]string
}

// openSettings shows a plugin's settings, in a sheet over the plugins.
func (section *Section) openSettings(plugin *plugins.Plugin) {
	sheet := &pluginSettings{plugin: plugin, installed: section.installed, title: plugin.Name + " settings",
		drafts: map[string]string{}, choices: map[string]int{}, descriptions: map[string][]string{}}
	for _, setting := range plugin.Settings {
		sheet.descriptions[setting.ID] = strings.Fields(setting.Description)
		value, _ := plugin.Values[setting.ID].(string)
		switch setting.Type {
		case manifest.SettingText, manifest.SettingSecret:
			sheet.drafts[setting.ID] = value
		case manifest.SettingChoice:
			sheet.choices[setting.ID] = max(0, slices.Index(setting.Choices, value))
		}
	}
	section.settingsSheet = sheet
}

// buildPluginSettings is the sheet of a plugin's settings, when one is open; every change is saved
// as it is made, so the sheet has nothing to apply.
func (section *Section) buildPluginSettings(context *ui.Context) {
	sheet := section.settingsSheet
	if sheet == nil {
		return
	}
	closing := false
	dismissed := context.Sheet(sheet.title, ui.SheetOptions{Width: ui.Fixed(pluginSettingsWidth)}, func() {
		context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 20, Padding: ui.Padding{Top: 4, Bottom: 12}}, func() {
			for _, setting := range sheet.plugin.Settings {
				sheet.buildSetting(context, setting)
			}
		})
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 12, AlignY: ui.Center}, func() {
			context.Caption("Saved as you change them. The plugin starts again with them.")
			context.Spacer()
			closing = context.PrimaryButton("Done")
		})
	})
	if dismissed || closing {
		sheet.saveDrafts()
		section.settingsSheet = nil
	}
}

// buildSetting is one setting: a switch for a boolean, or else a field or a list of choices.
func (sheet *pluginSettings) buildSetting(context *ui.Context, setting manifest.Setting) {
	context.Push(setting.ID)
	defer context.Pop()
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 8}, func() {
		context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 2}, func() {
			sheet.buildSettingTitle(context, setting)
			sheet.buildDescription(context, setting.ID)
		})
		switch setting.Type {
		case manifest.SettingChoice:
			sheet.buildChoice(context, setting)
		case manifest.SettingText, manifest.SettingSecret:
			sheet.buildField(context, setting)
		}
	})
}

// buildDescription is what a setting is for, in soft ink, wrapped to the sheet's width.
func (sheet *pluginSettings) buildDescription(context *ui.Context, id string) {
	words := sheet.descriptions[id]
	if len(words) == 0 {
		return
	}
	controls.Wrapped(context, words, ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkSoft})
}

// buildSettingTitle is a setting's title, with its switch at the right for a boolean.
func (sheet *pluginSettings) buildSettingTitle(context *ui.Context, setting manifest.Setting) {
	if setting.Type != manifest.SettingBoolean {
		context.Text(titleOf(setting), ui.TextStyle{Weight: draw2d.Medium})
		return
	}
	on, _ := sheet.plugin.Values[setting.ID].(bool)
	// the setting's own scope tells its switch from the others, so the title alone names it
	if context.Toggle(titleOf(setting), &on) {
		_ = sheet.installed.Choose(sheet.plugin, setting.ID, on) // Choose says what failed
	}
}

// titleOf is what a setting is called: its title, or its id when it has none.
func titleOf(setting manifest.Setting) string {
	if setting.Title == "" {
		return setting.ID
	}
	return setting.Title
}

// buildChoice is the list of a setting's choices, saved as one is chosen.
func (sheet *pluginSettings) buildChoice(context *ui.Context, setting manifest.Setting) {
	chosen := sheet.choices[setting.ID]
	if context.Select("##choice", &chosen, setting.Choices) {
		if sheet.installed.Choose(sheet.plugin, setting.ID, setting.Choices[chosen]) != nil {
			return // Choose said what failed; the list shows the value kept again
		}
		sheet.choices[setting.ID] = chosen
	}
}

// buildField is the field of a text or a secret; it saves once left, not at each key, as each save
// starts the plugin's program again.
func (sheet *pluginSettings) buildField(context *ui.Context, setting manifest.Setting) {
	draft := sheet.drafts[setting.ID]
	options := ui.TextFieldOptions{Label: titleOf(setting), Secret: setting.Type == manifest.SettingSecret}
	if context.TextFieldWith("##field", &draft, options) {
		sheet.drafts[setting.ID] = draft
	}
	if !context.FieldFocused("##field") {
		sheet.saveDraft(setting.ID)
	}
}

// saveDrafts saves every field's draft as the sheet closes: the last one may not have been left yet.
func (sheet *pluginSettings) saveDrafts() {
	for id := range sheet.drafts {
		sheet.saveDraft(id)
	}
}

// saveDraft saves a field that differs from the value kept; one that fails goes back to it, so it
// is not tried again each frame.
func (sheet *pluginSettings) saveDraft(id string) {
	kept, _ := sheet.plugin.Values[id].(string)
	if sheet.drafts[id] == kept {
		return
	}
	if err := sheet.installed.Choose(sheet.plugin, id, sheet.drafts[id]); err != nil {
		sheet.drafts[id] = kept
	}
}
