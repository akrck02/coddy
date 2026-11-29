package plugins

import (
	_ "embed" // the logos of the built-in plugins
	"slices"

	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
)

// gitLogo is from Simple Icons (https://simpleicons.org, CC0). The logo remains a trademark of its
// owner, used only to name what the plugin reads.
//
//go:embed pictures/git.svg
var gitLogo []byte

// GitName is the name of the built-in git plugin.
const GitName = "git"

// Git is the built-in plugin's version control.
var Git versioncontrol.VersionControl = git.Control

// GitMarker is what a git repository holds at its root.
const GitMarker = git.Marker

// BuiltIn are the plugins compiled into Coddy, run with no program between; each is on unless
// named in off.
func BuiltIn(off []string) []*Plugin {
	builtIn := &Plugin{BuiltIn: true, Manifest: manifest.Manifest{Name: GitName, Author: coddyAuthor, Icon: "git-branch",
		Description: "Reads git repositories: their branches, their changes and their history.",
		Requires: []manifest.Requirement{{Program: "git", Install: map[string][]string{
			"fedora":  {"sudo dnf install git"},
			"debian":  {"sudo apt install git"},
			"arch":    {"sudo pacman -S git"},
			"linux":   {"brew install git"},
			"darwin":  {"xcode-select --install", "brew install git"},
			"windows": {"winget install --id Git.Git --exact"},
		}}},
		Contributes: manifest.Contributions{VersionControl: &manifest.VersionControlContribution{Name: "Git", Marker: GitMarker}}}}
	builtIn.Badge = badgeOf(builtIn.Name, builtIn.Icon, "")
	builtIn.Badge.Source = gitLogo
	builtIn.Turn(!slices.Contains(off, GitName))
	builtIn.CheckRequirements()
	builtIn.Verified = isVerified(builtIn)
	return []*Plugin{builtIn}
}

// GitOff tells whether the built-in git plugin is listed and not ready, so folders are not read as
// git repositories.
func GitOff(listed []*Plugin) bool {
	for _, plugin := range listed {
		if plugin.BuiltIn && plugin.Name == GitName {
			return !plugin.Ready()
		}
	}
	return false
}
