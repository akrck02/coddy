package plugins

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

// Ask asks the plugin a request of the protocol, starting its program if needed, and waits for
// the answer (readSeconds at most, actionSeconds for an action), so it runs off the frame.
func Ask[Asked, Answer any](stop context.Context, plugin *Plugin, request sdk.Request[Asked, Answer], asked Asked) (Answer, error) {
	var answer Answer
	conn, err := plugin.running(stop)
	if err != nil {
		return answer, err
	}
	method := string(request)
	asking, cancel := context.WithTimeout(stop, waitOf(method))
	defer cancel()
	return answer, plugin.problem(nameOf(method, asked), conn.Call(asking, method, asked, &answer))
}

// waitOf is how long the answer to a request may take.
func waitOf(method string) time.Duration {
	if method == string(sdk.RunActionMethod) {
		return actionSeconds * time.Second
	}
	return readSeconds * time.Second
}

// nameOf names a request in its errors: an action by its own id, so a person knows which one
// failed, and any other by its method.
func nameOf(method string, asked any) string {
	if action, isAction := asked.(sdk.ActionParams); isAction {
		return action.Action
	}
	return method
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
	if err := conn.Call(starting, string(sdk.InitializeMethod), asked, &answer); err != nil {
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

// Stop ends the plugin's program, if it runs; its next use starts it again.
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

// readSeconds is long: listing a large repository's files, or a remote's pull requests, takes a while.
const readSeconds = 60
