package manifest

import (
	"runtime"
	"slices"

	"github.com/akrck02/coddy/editor/internal/install"
)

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
