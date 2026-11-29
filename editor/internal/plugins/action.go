package plugins

import (
	"context"
	"time"

	"github.com/akrck02/coddy/sdk"
)

// TODO(akrck02): an action could say where it applies (a file, a selection, a project) and the
// keys that run it; every action applies to the file open, from the menu, until a plugin needs more.

// Action is something a plugin does with the file open, listed in Coddy's menu.
type Action struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Run asks the plugin to run an action, starting its program if needed. It waits for the answer,
// so it runs off the frame.
func (plugin *Plugin) Run(stop context.Context, params sdk.ActionParams) (sdk.ActionResult, error) {
	var result sdk.ActionResult
	conn, err := plugin.running(stop)
	if err != nil {
		return result, err
	}
	asking, cancel := context.WithTimeout(stop, actionSeconds*time.Second)
	defer cancel()
	err = conn.Call(asking, string(sdk.RunActionMethod), params, &result)
	return result, plugin.problem(params.Action, err)
}
