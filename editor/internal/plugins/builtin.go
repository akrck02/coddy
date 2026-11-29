package plugins

import (
	_ "embed" // the logos of the built-in plugins
	"slices"

	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// gitLogo is from Simple Icons (https://simpleicons.org, CC0). The logo remains a trademark of its
// owner, used only to name what the plugin reads.
//
//go:embed pictures/git.svg
var gitLogo []byte

// gitName is the name of the built-in git plugin.
const gitName = "git"

// BuiltIn are the plugins compiled into Coddy, run with no program between; each is on unless
// named in off.
func BuiltIn(off []string) []*Plugin {
	builtIn := &Plugin{BuiltIn: true, Manifest: manifest.Manifest{Name: gitName, Author: coddyAuthor, Icon: "git-branch",
		Description: "Reads git repositories: their branches, their changes and their history.",
		Requires: []manifest.Requirement{{Program: "git", Install: map[string][]string{
			"fedora":  {"sudo dnf install git"},
			"debian":  {"sudo apt install git"},
			"arch":    {"sudo pacman -S git"},
			"linux":   {"brew install git"},
			"darwin":  {"xcode-select --install", "brew install git"},
			"windows": {"winget install --id Git.Git --exact"},
		}}},
		Contributes: manifest.Contributions{VersionControl: &manifest.VersionControlContribution{Name: "Git", Marker: git.Marker}}}}
	builtIn.Badge = badgeOf(builtIn.Name, builtIn.Icon, "")
	builtIn.Badge.Source = gitLogo
	builtIn.Turn(!slices.Contains(off, gitName))
	builtIn.CheckRequirements()
	return []*Plugin{builtIn}
}

// VersionControls are the version controls of the plugins ready, each with the marker a
// repository of it holds at its root: git first, unless its built-in plugin is listed and not
// ready. A plugin turned on later reads only the folders opened after it.
func VersionControls(listed []*Plugin) []workspace.Marked {
	var marked []workspace.Marked
	if !gitOff(listed) {
		marked = append(marked, workspace.Marked{Marker: git.Marker, Control: git.Control})
	}
	for _, plugin := range listed {
		if control := plugin.Contributes.VersionControl; plugin.Ready() && !plugin.BuiltIn && control != nil {
			marked = append(marked, workspace.Marked{Marker: control.Marker, Control: plugin.VersionControl()})
		}
	}
	return marked
}

// gitOff tells whether the built-in git plugin is listed and not ready, so folders are not read as
// git repositories.
func gitOff(listed []*Plugin) bool {
	for _, plugin := range listed {
		if plugin.BuiltIn && plugin.Name == gitName {
			return !plugin.Ready()
		}
	}
	return false
}
