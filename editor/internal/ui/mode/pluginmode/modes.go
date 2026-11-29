package pluginmode

import (
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
)

// Modes are the modes of the plugins on, for the rail. A plugin turned on later adds its mode at
// the next start, as its language servers.
func Modes(installed []*plugins.Plugin) []mode.Mode {
	var modes []mode.Mode
	for _, plugin := range installed {
		if plugin.Ready() && plugin.Contributes.Mode != nil {
			modes = append(modes, New(plugin))
		}
	}
	return modes
}
