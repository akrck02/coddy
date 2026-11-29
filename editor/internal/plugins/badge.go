package plugins

import (
	"hash/fnv"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/akrck02/go-renderer/draw2d"
)

// Badge is the picture that stands for a plugin in the settings, resolved once when it is read.
type Badge struct {
	// Icon is one of Lucide's names.
	Icon string
	// File is the absolute path of an icon file inside the plugin's folder.
	File string
	// Initial is drawn when the plugin gives neither Icon nor File.
	Initial string
	// Source is the SVG of a built-in plugin's logo.
	Source []byte
	// Colour, chosen from the name, fills the Initial's badge and inks a Lucide icon.
	Colour draw2d.Color
}

// badgeColours are mid tones that hold white letters on light and dark backgrounds alike.
var badgeColours = []draw2d.Color{
	draw2d.MustHex("#5b6cd9"), // indigo
	draw2d.MustHex("#1f9e8f"), // teal
	draw2d.MustHex("#d97a2b"), // orange
	draw2d.MustHex("#d64f72"), // rose
	draw2d.MustHex("#8b5cf6"), // violet
	draw2d.MustHex("#2f8fd6"), // sky
	draw2d.MustHex("#3f9f4f"), // green
	draw2d.MustHex("#b0623a"), // clay
}

// badgeOf refuses an icon file outside the folder, leaving the Initial's badge.
func badgeOf(name, icon, folder string) Badge {
	badge := Badge{Initial: initialOf(name), Colour: badgeColour(name)}
	switch {
	case !isIconFile(icon):
		badge.Icon = icon
	case folder != "":
		badge.File, _ = iconFile(folder, icon) // a refused file leaves the Initial's badge
	}
	return badge
}

// badgeColour hashes the name, so a plugin keeps its colour across runs and computers.
func badgeColour(name string) draw2d.Color {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(name)) // a hash's Write never fails
	return badgeColours[hash.Sum32()%uint32(len(badgeColours))]
}

// initialOf is a name's first letter in upper case, "?" for an empty name.
func initialOf(name string) string {
	first, _ := utf8.DecodeRuneInString(name)
	if first == utf8.RuneError {
		return "?"
	}
	return string(unicode.ToUpper(first))
}

var iconExtensions = []string{".svg", ".png"}

// isIconFile tells whether a manifest's icon names a file rather than one of Lucide's icons.
func isIconFile(icon string) bool {
	extension := strings.ToLower(filepath.Ext(icon))
	for _, each := range iconExtensions {
		if extension == each {
			return true
		}
	}
	return false
}

// iconFile's inside is false for a path that leaves the folder.
func iconFile(folder, icon string) (path string, inside bool) {
	if !filepath.IsLocal(icon) {
		return "", false
	}
	return filepath.Join(folder, icon), true
}

const coddyAuthor = "Coddy"

// coddyPlugins are the plugins in Coddy's own repository, in plugins/.
var coddyPlugins = []string{"go", "java", "kotlin", "github", "azure-devops", "python"}

// isVerified tells whether a plugin is built in, or from Coddy's repository and saying so.
func isVerified(plugin *Plugin) bool {
	return plugin.BuiltIn || (plugin.Author == coddyAuthor && slices.Contains(coddyPlugins, plugin.Name))
}
