package plugincards

import (
	"hash/fnv"
	"path/filepath"
	"unicode"
	"unicode/utf8"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/go-renderer/draw2d"
)

// badge is the picture that stands for a plugin on its card, made once when the section is made.
type badge struct {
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

// badgeOf is a plugin's badge: its logo, its Lucide icon or its icon file, else its initial. An
// icon file outside the plugin's folder is refused, leaving the initial's badge.
func badgeOf(plugin *plugins.Plugin) badge {
	made := badge{Initial: initialOf(plugin.Name), Colour: badgeColour(plugin.Name), Source: plugin.Logo}
	switch {
	case !manifest.IsIconFile(plugin.Icon):
		made.Icon = plugin.Icon
	case plugin.Folder != "":
		made.File, _ = iconFile(plugin.Folder, plugin.Icon) // a refused file leaves the initial's badge
	}
	return made
}

// badgesOf are the badges of the plugins installed, by plugin.
func badgesOf(installed []*plugins.Plugin) map[*plugins.Plugin]badge {
	badges := make(map[*plugins.Plugin]badge, len(installed))
	for _, plugin := range installed {
		badges[plugin] = badgeOf(plugin)
	}
	return badges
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

// iconFile's inside is false for a path that leaves the folder.
func iconFile(folder, icon string) (path string, inside bool) {
	if !filepath.IsLocal(icon) {
		return "", false
	}
	return filepath.Join(folder, icon), true
}
