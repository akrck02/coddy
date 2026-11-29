package plugins

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/configuration"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
)

// MakeFolder makes the plugins folder, so the settings can open it before any plugin is installed.
func MakeFolder(folder string) error { return os.MkdirAll(folder, 0o755) }

// Find reads every plugin installed in a folder, one subfolder each; each is on unless named in
// off. A plugin whose manifest cannot be read is listed failed, named by its subfolder.
func Find(folder string, off []string) []*Plugin {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil // no plugins folder: no plugin installed
	}
	var found []*Plugin
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		pluginFolder := filepath.Join(folder, entry.Name())
		declared, err := manifest.Read(pluginFolder)
		if err != nil {
			declared.Name = entry.Name()
		}
		plugin := &Plugin{Manifest: declared, Folder: pluginFolder, On: !slices.Contains(off, declared.Name),
			Badge: badgeOf(declared.Name, declared.Icon, pluginFolder)}
		if err == nil {
			err = plugin.readSettings(settingsFolderOf(folder))
		}
		plugin.Tell(err)
		plugin.CheckRequirements()
		plugin.Verified = isVerified(plugin)
		found = append(found, plugin)
	}
	return found
}

// DefaultFolder is where plugins are installed: plugins/ in Coddy's own folder.
func DefaultFolder() string {
	return configuration.Path("plugins") // "" without a configuration folder: no plugins are read
}
