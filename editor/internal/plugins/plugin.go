package plugins

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/akrck02/coddy/sdk"
	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

const (
	// startSeconds is how long a plugin's program has to answer initialize
	startSeconds = 10
	// actionSeconds is long: printing a long file with a browser takes a while
	actionSeconds = 120
)

const (
	stateOff = "Off"
	stateOn  = "On"
)

// TODO(akrck02): a plugin that crashes starts again each time it is used; it could stop trying
// after a few crashes in a row.

// Plugin is one plugin installed: its manifest, whether it is on, and its program once started.
type Plugin struct {
	Manifest
	Folder string
	Badge  Badge
	// BuiltIn is compiled into Coddy: it has no folder and no program.
	BuiltIn bool
	// On is changed only on the frame goroutine, with Turn.
	On bool
	// State is off, on, or failed with its error's code, made when it changes.
	State string
	// Verified is one of Coddy's own plugins.
	Verified bool
	// Missing, Installable and Warning are made by CheckRequirements.
	Missing []Missing
	// Installable tells whether Coddy can install one of the missing programs itself.
	Installable bool
	// Warning is its last error or the programs it misses; "" when all is well.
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
	plugin.State = plugin.stateWords()
	plugin.Warning = plugin.warningWords()
}

// Tell keeps the outcome of the plugin's last use for its state, on the frame goroutine.
func (plugin *Plugin) Tell(err error) {
	if errors.Is(err, jsonrpc.RequestFailed) {
		err = nil // the plugin answered that it could not: it works
	}
	plugin.failed = failure.CodeOf(err)
	plugin.State = plugin.stateWords()
	plugin.Warning = plugin.warningWords()
}

func (plugin *Plugin) stateWords() string {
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
	err = conn.Call(asking, sdk.RunActionMethod, params, &result)
	return result, plugin.problem(params.Action, err)
}

// ask calls a method of the plugin, waiting readSeconds at most.
func (plugin *Plugin) ask(stop context.Context, method string, params, result any) error {
	conn, err := plugin.running(stop)
	if err != nil {
		return err
	}
	asking, cancel := context.WithTimeout(stop, readSeconds*time.Second)
	defer cancel()
	return plugin.problem(method, conn.Call(asking, method, params, result))
}

// problem codes a call's error, and stops a plugin that crashed or timed out to start afresh.
func (plugin *Plugin) problem(method string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.DeadlineExceeded):
		plugin.Stop()
		return failure.Wrap(Timeout, plugin.Name+": "+method, err)
	case errors.Is(err, jsonrpc.Stopped), errors.Is(err, jsonrpc.BadMessage):
		plugin.Stop()
		return failure.Wrap(Crashed, plugin.Name+": "+method, err)
	}
	return err // the plugin's own answer of what it could not do
}

// running is the connection to the plugin's program, started and initialized if needed.
func (plugin *Plugin) running(stop context.Context) (*jsonrpc.Conn, error) {
	plugin.lock.Lock()
	defer plugin.lock.Unlock()
	if plugin.conn != nil {
		select {
		case <-plugin.conn.Done():
		default:
			return plugin.conn, nil
		}
	}
	settings, err := plugin.startingSettings()
	if err != nil {
		return nil, err
	}
	conn, err := plugin.start()
	if err != nil {
		return nil, err
	}
	starting, cancel := context.WithTimeout(stop, startSeconds*time.Second)
	defer cancel()
	var answer sdk.InitializeResult
	asked := sdk.InitializeParams{ProtocolVersion: sdk.ProtocolVersion, Settings: settings}
	if err := conn.Call(starting, sdk.InitializeMethod, asked, &answer); err != nil {
		plugin.stopLocked()
		return nil, failure.Wrap(NotStarted, plugin.Name, err)
	}
	if answer.ProtocolVersion != sdk.ProtocolVersion {
		plugin.stopLocked()
		return nil, failure.Wrap(ProtocolVersion, plugin.Name, nil)
	}
	return conn, nil
}

func (plugin *Plugin) start() (*jsonrpc.Conn, error) {
	if len(plugin.Command) == 0 {
		return nil, failure.Wrap(NotStarted, plugin.Name+" has no command", nil)
	}
	program := plugin.Command[0]
	if inFolder := filepath.Join(plugin.Folder, program); fileExists(inFolder) {
		program = inFolder
	}
	process := exec.Command(program, plugin.Command[1:]...)
	process.Dir = plugin.Folder
	process.Stderr = os.Stderr
	input, err := process.StdinPipe()
	if err != nil {
		return nil, failure.Wrap(NotStarted, plugin.Name, err)
	}
	output, err := process.StdoutPipe()
	if err != nil {
		return nil, failure.Wrap(NotStarted, plugin.Name, err)
	}
	if err := process.Start(); err != nil {
		return nil, failure.Wrap(NotStarted, plugin.Name, err)
	}
	conn := jsonrpc.NewConn(output, input, nil)
	// the process is waited for once its output ends, so every read is done before Wait
	go func() {
		<-conn.Done()
		_ = process.Wait() // how it ended is already told by the call that saw it end
	}()
	plugin.process, plugin.conn = process, conn
	return conn, nil
}

func (plugin *Plugin) Stop() {
	plugin.lock.Lock()
	defer plugin.lock.Unlock()
	plugin.stopLocked()
}

func (plugin *Plugin) stopLocked() {
	if plugin.process == nil {
		return
	}
	_ = plugin.process.Process.Kill() // fails only if it has ended already, which is what is wanted
	plugin.process, plugin.conn = nil, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
