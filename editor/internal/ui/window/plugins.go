package window

import (
	"context"
	"path/filepath"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/sdk"
	ui "github.com/akrck02/go-ui"
	platform "github.com/akrck02/go-ui/window"
)

// pluginWork is the key of the plugins' actions in work: one runs at a time, and a new one
// replaces the one still running.
const pluginWork = "plugin action"

// made is a file an action made, which the menu offers to open.
type made struct {
	path  string
	label string // the menu item, made once: "Open lamp.pdf"
}

// Plugins are the plugins installed, on or off, to remember those on.
func (application *Window) Plugins() []*plugins.Plugin { return application.settings.Plugins }

// stopPlugins ends every plugin's program, as the window closes.
func (application *Window) stopPlugins() {
	for _, plugin := range application.settings.Plugins {
		plugin.Stop()
	}
}

// buildPluginItems are the menu's items of the plugins on: each action, for the file open, and the
// file an action made last, to open.
func (application *Window) buildPluginItems(context *ui.Context) {
	if application.viewer.IsOpen() {
		for _, plugin := range application.settings.Plugins {
			if !plugin.Ready() {
				continue
			}
			for _, action := range plugin.Contributes.Actions {
				if context.MenuItem("puzzle", action.Title, "") {
					application.runAction(plugin, action.ID)
				}
			}
		}
	}
	if application.made.path != "" && context.MenuItem("external-link", application.made.label, "") {
		if !platform.OpenLink(application.made.path) {
			application.toast.Say("No program here opens " + filepath.Base(application.made.path))
		}
	}
}

// runAction asks a plugin to run an action on the file open, off the frame, and shows its answer.
func (application *Window) runAction(plugin *plugins.Plugin, action string) {
	reference := application.viewer.Reference
	if reference.Project < 0 || reference.Project >= len(application.workspace.Projects) {
		return
	}
	project := application.workspace.Projects[reference.Project]
	params := sdk.ActionParams{Action: action, File: filepath.Join(project.Path, reference.Path)}
	application.work.Run(pluginWork, func(stop context.Context) func() {
		result, err := plugins.Ask(stop, plugin, sdk.RunActionMethod, params)
		return func() { application.showActionResult(plugin, result, err) }
	})
}

// showActionResult tells what an action did: its error with its code, its note, or the file it
// made, which the menu then offers to open.
func (application *Window) showActionResult(plugin *plugins.Plugin, result sdk.ActionResult, err error) {
	plugin.Tell(err)
	if err != nil {
		application.toast.Say(err.Error())
		return
	}
	if result.Created != "" {
		name := filepath.Base(result.Created)
		application.made = made{path: result.Created, label: "Open " + name}
		application.toast.Say("Made " + name + ": open it from the menu")
	}
	if result.Note != "" {
		application.toast.Say(result.Note)
	}
}

// RestartAsked tells whether the window was closed to start again, for the program to do so.
func (application *Window) RestartAsked() bool { return application.plugins.RestartAsked() }
