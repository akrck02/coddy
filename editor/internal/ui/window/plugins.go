package window

import (
	"path/filepath"
)

// stopPlugins ends every plugin's program, as the window closes.
func (application *Window) stopPlugins() {
	for _, plugin := range application.settings.Plugins {
		plugin.Stop()
	}
}

// FileOpen is the path on disk of the file open, "" when none is, for the plugins' actions.
func (application *Window) FileOpen() string {
	reference := application.viewer.Reference
	if !application.viewer.IsOpen() || reference.Project < 0 || reference.Project >= len(application.workspace.Projects) {
		return ""
	}
	return filepath.Join(application.workspace.Projects[reference.Project].Path, reference.Path)
}

// RestartAsked tells whether the window was closed to start again, for the program to do so.
func (application *Window) RestartAsked() bool { return application.plugins.RestartAsked() }
