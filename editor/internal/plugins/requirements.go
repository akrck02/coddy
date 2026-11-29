package plugins

import (
	"runtime"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/install"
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
		if _, err := install.Find(requirement.Program); err == nil {
			continue
		}
		command := requirement.InstallCommand()
		missing := Missing{Requirement: requirement, Command: command, Runnable: install.Runnable(command)}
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

// Requirement is a program a plugin needs, and how to install it on each system.
type Requirement struct {
	// Program is the program's name on the PATH: "pandoc".
	Program string `json:"program"`
	// Install are the install commands by GOOS ("linux") and by distribution family ("fedora"),
	// the family's first; Coddy offers the first whose installer is on the computer.
	Install map[string][]string `json:"install"`
	// Environment is added to Coddy's own while the install runs: ["GOTOOLCHAIN=auto"].
	Environment []string `json:"environment"`
}

// InstallCommand is the command that installs the program on this computer, "" when the plugin
// gives none for its system.
func (requirement Requirement) InstallCommand() string {
	return install.Choose(installCommands(requirement.Install, runtime.GOOS, install.Distribution()))
}

// installCommands are the distribution family's commands, then the system's.
func installCommands(byPlatform map[string][]string, system, distribution string) []string {
	commands := slices.Clone(byPlatform[distribution])
	if distribution == "" {
		commands = nil
	}
	return append(commands, byPlatform[system]...)
}
