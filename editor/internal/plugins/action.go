package plugins

import (
	"context"
	"time"

	"github.com/akrck02/coddy/sdk"
)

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
