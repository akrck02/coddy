package pluginmenu

import (
	"context"
	"path/filepath"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/sdk"
	ui "github.com/akrck02/go-ui"
	platform "github.com/akrck02/go-ui/window"
)

// actionWork is the key of the plugins' actions in work: one runs at a time, and a new one
// replaces the one still running.
const actionWork = "plugin action"

// made is a file an action made, which the menu offers to open.
type made struct {
	path  string
	label string // the menu item, made once: "Open lamp.pdf"
}

// buildActionItems are the actions of the plugins ready, for the file open, and the file an action
// made last, to open.
func (menu *Menu) buildActionItems(context *ui.Context) {
	if menu.window.FileOpen() != "" {
		for _, plugin := range menu.installed {
			if !plugin.Ready() {
				continue
			}
			for _, action := range plugin.Contributes.Actions {
				if context.MenuItem("puzzle", action.Title, "") {
					menu.RunAction(plugin, action.ID)
				}
			}
		}
	}
	if menu.made.path != "" && context.MenuItem("external-link", menu.made.label, "") {
		if !platform.OpenLink(menu.made.path) {
			menu.models.Toast.Say("No program here opens " + filepath.Base(menu.made.path))
		}
	}
}

// RunAction asks a plugin to run an action on the file open, off the frame, and tells its answer.
func (menu *Menu) RunAction(plugin *plugins.Plugin, action string) {
	file := menu.window.FileOpen()
	if file == "" {
		return
	}
	params := sdk.ActionParams{Action: action, File: file}
	menu.models.Work.Run(actionWork, func(stop context.Context) func() {
		result, err := plugins.Ask(stop, plugin, sdk.RunActionMethod, params)
		return func() { menu.showActionResult(plugin, result, err) }
	})
}

// Made is the file an action made last and the menu's item that opens it; "" before any.
func (menu *Menu) Made() (path, label string) { return menu.made.path, menu.made.label }

// showActionResult tells what an action did: its error with its code, its note, or the file it
// made, which the menu then offers to open.
func (menu *Menu) showActionResult(plugin *plugins.Plugin, result sdk.ActionResult, err error) {
	plugin.Tell(err)
	toast := menu.models.Toast
	if err != nil {
		toast.Say(err.Error())
		return
	}
	if result.Created != "" {
		name := filepath.Base(result.Created)
		menu.made = made{path: result.Created, label: "Open " + name}
		toast.Say("Made " + name + ": open it from the menu")
	}
	if result.Note != "" {
		toast.Say(result.Note)
	}
}
