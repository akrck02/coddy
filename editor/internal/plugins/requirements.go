package plugins

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/execution/programs"
)

// Missing is a program a plugin requires that is not on this computer.
type Missing struct {
	Requirement
	// Command installs it here, "" when the plugin gives none for this system.
	Command string
	// Runnable tells whether Coddy can run Command itself: its installer is here, and it asks for
	// no password.
	Runnable bool
}

// CheckRequirements keeps the required programs that are missing. It looks through the PATH, so
// it never runs in a frame.
func (plugin *Plugin) CheckRequirements() {
	plugin.Missing = plugin.Missing[:0]
	plugin.Installable = false
	for _, requirement := range plugin.Requires {
		if _, err := programs.Find(requirement.Program); err == nil {
			continue
		}
		command := requirement.InstallCommand()
		missing := Missing{Requirement: requirement, Command: command, Runnable: programs.Runnable(command)}
		plugin.Missing = append(plugin.Missing, missing)
		plugin.Installable = plugin.Installable || missing.Runnable
	}
	plugin.Warning = plugin.warningWords()
}

func (plugin *Plugin) warningWords() string {
	var warnings []string
	if plugin.Failed() {
		warnings = append(warnings, plugin.State)
	}
	for _, missing := range plugin.Missing {
		switch {
		case missing.Runnable:
			warnings = append(warnings, missing.Program+" is not installed: the download button installs it")
		case missing.Command != "":
			warnings = append(warnings, missing.Program+" is not installed: click to see how to install it")
		default:
			warnings = append(warnings, missing.Program+" is not installed, and the plugin says not how to install it here")
		}
	}
	return strings.Join(warnings, " · ")
}

// Ready tells whether the plugin is on and nothing it requires is missing.
func (plugin *Plugin) Ready() bool { return plugin.On && len(plugin.Missing) == 0 }
