// Package manifest is what a plugin's plugin.json declares: its program, the protocol it speaks,
// what it contributes, the settings a person can set and the programs it requires. It reads and
// checks the file, and runs nothing.
package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/akrck02/go-renderer/failure"
)

// FileName is the file in a plugin's folder that says what it adds.
const FileName = "plugin.json"

// Manifest is what a plugin's plugin.json says. Fields it does not know are ignored.
type Manifest struct {
	// Format is the version of plugin.json's format the file is written in; 0, for a file that
	// names none, is FirstFormat.
	Format      int    `json:"format"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	// Author is shown on the plugin's card in the settings: "Coddy" for its own.
	Author string `json:"author"`
	// Icon stands for the plugin in the settings: one of Lucide's names ("coffee"), or an SVG or
	// PNG file of the plugin's folder ("icon.svg"). Empty draws its initial on a colour of its own.
	Icon string `json:"icon"`
	// Command runs the plugin's program: its first word is a file of the plugin's folder, or else
	// a program on the PATH.
	Command []string `json:"command"`
	// Speaks is the protocol its program speaks: SpeaksLanguageServer or SpeaksCoddy.
	Speaks string `json:"speaks"`
	// Requires are the programs the plugin needs, its own among them when it is not in its folder.
	Requires []Requirement `json:"requires"`
	// Settings are what a person can set; the program is given their values when it starts.
	Settings    []Setting     `json:"settings"`
	Contributes Contributions `json:"contributes"`
}

// The protocols a plugin's program may speak.
const (
	// SpeaksLanguageServer is the Language Server Protocol: the plugin contributes only its
	// languageServer, since what the server can do is the protocol's own.
	SpeaksLanguageServer = "lsp"
	// SpeaksCoddy is Coddy's plugin protocol (the sdk package).
	SpeaksCoddy = "coddy"
)

// Read reads the plugin.json of a plugin's folder.
func Read(folder string) (Manifest, error) {
	path := filepath.Join(folder, FileName)
	content, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, failure.Wrap(Invalid, path, err)
	}
	var manifest Manifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return Manifest{}, failure.Wrap(Invalid, path, err)
	}
	if problem := manifest.check(); problem != "" {
		return Manifest{}, failure.Wrap(Invalid, path+": "+problem, nil)
	}
	return manifest, nil
}

// check tells what is wrong in a manifest, empty when nothing is.
func (manifest Manifest) check() (problem string) {
	added := manifest.Contributes
	switch {
	case manifest.Name == "":
		return "no name"
	case len(manifest.Command) == 0:
		return "no command to run its program"
	case manifest.Speaks == SpeaksLanguageServer && (added.LanguageServer == nil || len(added.LanguageServer.Languages) == 0):
		return "a language server needs the languages it reads"
	case manifest.Speaks == SpeaksLanguageServer && (len(added.Actions) > 0 || added.VersionControl != nil ||
		added.ReviewSource != nil || added.Mode != nil):
		return "a language server contributes only its languageServer"
	case manifest.Speaks == SpeaksCoddy && added.LanguageServer != nil:
		return "a languageServer needs a program that speaks lsp"
	case manifest.Speaks != SpeaksLanguageServer && manifest.Speaks != SpeaksCoddy:
		return `speaks is "lsp" or "coddy"`
	case added.VersionControl != nil && added.VersionControl.Marker == "":
		return "a version control needs a marker"
	case added.Mode != nil && added.Mode.Name == "":
		return "a mode needs a name"
	case IsIconFile(manifest.Icon) && !filepath.IsLocal(manifest.Icon):
		return "an icon file must be inside the plugin's folder"
	case slices.ContainsFunc(manifest.Requires, func(requirement Requirement) bool { return requirement.Program == "" }):
		return "a requirement needs its program"
	case len(manifest.Settings) > 0 && (!filepath.IsLocal(manifest.Name) || filepath.Base(manifest.Name) != manifest.Name):
		return "a plugin with settings needs a name that can name a file"
	}
	return settingsProblem(manifest.Settings)
}

var iconExtensions = []string{".svg", ".png"}

// IsIconFile tells whether a manifest's icon names a file rather than one of Lucide's icons.
func IsIconFile(icon string) bool {
	extension := strings.ToLower(filepath.Ext(icon))
	for _, each := range iconExtensions {
		if extension == each {
			return true
		}
	}
	return false
}
