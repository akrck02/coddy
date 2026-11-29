package plugins

import (
	"context"

	"github.com/akrck02/coddy/sdk"
)

// ModeContribution is a mode a plugin adds, its icon one of Lucide's names ("list-todo").
type ModeContribution struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// DrawMode asks the plugin for a frame of its screen, off the frame. params and result are the
// sdk/screen package's, left to the window as they are go-ui's.
func (plugin *Plugin) DrawMode(stop context.Context, params, result any) error {
	return plugin.ask(stop, sdk.ModeFrameMethod, params, result)
}
