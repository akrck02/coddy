// Package plugins finds the installed plugins and talks to their programs. A plugin is a folder
// whose plugin.json (the manifest package) names a program. A program that speaks lsp is a
// language server, which the fleet runs, not this package. One that speaks coddy is started here
// at its first use, sent initialize with its settings, and then asked every request of the sdk's
// protocol with one function, Ask: an action, a version control's question, a review source's
// list. A program that crashes or misses its time is stopped and starts again at its next use, so
// it cannot take the window with it. Git is the one plugin with no program (BuiltIn): its code is compiled in.
// Here are also what each plugin requires and its settings' values; what a plugin adds is drawn
// by the panes, not here.
package plugins

import (
	"errors"
	"os/exec"
	"slices"
	"sync"

	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

const (
	stateOff = "Off"
	stateOn  = "On"
)

// TODO(akrck02): a plugin that crashes starts again each time it is used; it could stop trying
// after a few crashes in a row.

// Plugin is one plugin installed: its manifest, whether it is on, and its program once started.
type Plugin struct {
	manifest.Manifest
	Folder string
	// Logo is the SVG that stands for a built-in plugin, nil for the others.
	Logo []byte
	// BuiltIn is compiled into Coddy: it has no folder and no program.
	BuiltIn bool
	// On is changed only on the frame goroutine, with Turn.
	On bool
	// Missing are the programs it requires that are not here, found by CheckRequirements.
	Missing []Missing
	// Warning is its last error or the programs it misses, "" when all is well; CheckRequirements,
	// Turn and KeepOutcome make it again.
	Warning    string
	Installing bool
	// Values are each setting's value by id, replaced whole under lock: the program may be
	// starting with them off the frame.
	Values map[string]any
	// failed is the code of its last error, nil while it works
	failed *failure.Code
	// settingsFile keeps chosen, the values the person set
	settingsFile string
	chosen       map[string]any
	// secrets is the system's keyring when nil
	secrets Keyring

	lock    sync.Mutex
	process *exec.Cmd
	conn    *jsonrpc.Conn
}

// Turn turns the plugin on or off; off stops its program.
func (plugin *Plugin) Turn(on bool) {
	plugin.On = on
	if !on {
		plugin.Stop()
	}
	plugin.Warning = plugin.warningWords()
}

// KeepOutcome keeps the outcome of the plugin's last use for its state, on the frame goroutine. It
// tells the person nothing: the plugin's card reads the state it leaves.
func (plugin *Plugin) KeepOutcome(err error) {
	if errors.Is(err, jsonrpc.RequestFailed) {
		err = nil // the plugin answered that it could not: it works
	}
	plugin.failed = failure.CodeOf(err)
	plugin.Warning = plugin.warningWords()
}

// State is off, on, or failed with its error's code.
func (plugin *Plugin) State() string {
	switch {
	case !plugin.On:
		return stateOff
	case plugin.failed != nil:
		return "Failed: " + plugin.failed.Name()
	}
	return stateOn
}

// Failed tells whether the plugin is on and its last use failed.
func (plugin *Plugin) Failed() bool { return plugin.On && plugin.failed != nil }

// Verified tells whether the plugin is one of Coddy's own.
func (plugin *Plugin) Verified() bool {
	return plugin.BuiltIn || (plugin.Author == coddyAuthor && slices.Contains(coddyPlugins, plugin.Name))
}

// NeedsRestart tells whether turning the plugin on or off waits for Coddy's next start.
func (plugin *Plugin) NeedsRestart() bool {
	added := plugin.Contributes
	return added.LanguageServer != nil || added.VersionControl != nil || added.Mode != nil
}

const coddyAuthor = "Coddy"

// coddyPlugins are the plugins in Coddy's own repository, in plugins/.
var coddyPlugins = []string{"go", "java", "kotlin", "github", "azure-devops", "python"}
