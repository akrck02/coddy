// Package configuration is Coddy's own folder, in the person's configuration folder, where it keeps
// what it remembers between runs: themes, keys, plugins, viewed files, servers' indexes.
package configuration

import (
	"os"
	"path/filepath"
)

// folderName is the name of Coddy's own folder.
const folderName = "coddy"

// Path is where Coddy keeps a file or folder of its own, by name ("themes", "reviewed.json"), or
// "" on a system with no configuration folder, where nothing is kept.
func Path(name string) string {
	folder, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(folder, folderName, name)
}
