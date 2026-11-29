package plugins

import "os"

// MakeFolder makes the plugins folder, so the settings can open it before any plugin is installed.
func MakeFolder(folder string) error { return os.MkdirAll(folder, 0o755) }
