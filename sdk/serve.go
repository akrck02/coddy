package sdk

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"

	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

// RunAction runs one of the manifest's actions. Its error is shown to the person.
type RunAction func(params ActionParams) (ActionResult, error)

// Initialize is given the settings' values by id (a string, or a bool for a "boolean" setting)
// before any other request; the program is started again when one changes.
type Initialize func(settings map[string]any)

// Handlers are what a plugin answers: each is left nil when its manifest does not contribute it.
type Handlers struct {
	Initialize     Initialize
	RunAction      RunAction
	VersionControl VersionControl
	ReviewSource   ReviewSource
	// DrawMode answers mode/frame: give it screen.Screen.Answer, so only plugins with a screen
	// depend on go-ui.
	DrawMode Answer
}

// Answer answers a request from its params as they came; On makes one from a handler of the
// request's own types.
type Answer func(params json.RawMessage) (any, error)

// On is the Answer of a request by a handler of its types: it decodes the params for handle, and
// refuses those it cannot read with jsonrpc.BadMessage. It is vscode-jsonrpc's onRequest, the
// other half of Request.
func On[Asked, Answered any](request Request[Asked, Answered], handle func(Asked) (Answered, error)) Answer {
	return func(params json.RawMessage) (any, error) {
		var asked Asked
		if err := json.Unmarshal(params, &asked); err != nil {
			return nil, failure.Wrap(jsonrpc.BadMessage, string(request), err)
		}
		return handle(asked)
	}
}

// Serve answers Coddy over standard input and output until Coddy closes them. The program must
// write nothing else to standard output: logs go to standard error.
func Serve(handlers Handlers) error { return ServeOver(os.Stdin, os.Stdout, handlers) }

// ServeOver is Serve over any reader and writer, for tests. Requests are answered one at a time,
// so handlers need no locks of their own.
func ServeOver(reader io.Reader, writer io.Writer, handlers Handlers) error {
	answers := answersOf(handlers)
	var oneAtATime sync.Mutex
	conn := jsonrpc.NewConn(reader, writer, func(method string, params json.RawMessage) (any, error) {
		oneAtATime.Lock()
		defer oneAtATime.Unlock()
		return resultOf(answers, method, params)
	})
	<-conn.Done()
	if errors.Is(conn.Err(), io.EOF) {
		return nil // Coddy is done with the plugin
	}
	return conn.Err()
}

// resultOf answers a request with the answer of its method, if the plugin has one.
func resultOf(answers map[string]Answer, method string, params json.RawMessage) (any, error) {
	answer, found := answers[method]
	if !found {
		return nil, failure.Wrap(jsonrpc.UnknownMethod, method, nil)
	}
	return answer(params)
}

// answersOf are the answers of the handlers given, by method, made once as serving starts.
func answersOf(handlers Handlers) map[string]Answer {
	answers := map[string]Answer{string(InitializeMethod): initialized(handlers.Initialize)}
	if handlers.RunAction != nil {
		add(answers, RunActionMethod, handlers.RunAction)
	}
	if handlers.DrawMode != nil {
		answers[ModeFrameMethod] = handlers.DrawMode
	}
	if source := handlers.ReviewSource; source != nil {
		add(answers, ReviewListMethod, func(asked FolderParams) ([]Review, error) { return source.List(asked.Folder) })
		add(answers, ReviewCommentsMethod, source.Comments)
	}
	if control := handlers.VersionControl; control != nil {
		add(answers, BranchMethod, func(asked FolderParams) (string, error) { return control.Branch(asked.Folder) })
		add(answers, DefaultBaseMethod, func(asked FolderParams) (string, error) { return control.DefaultBase(asked.Folder) })
		add(answers, FilesMethod, func(asked FolderParams) ([]string, error) { return control.Files(asked.Folder) })
		add(answers, ChangesMethod, control.Changes)
		add(answers, ReadMethod, control.Read)
		add(answers, DiffMethod, control.Diff)
	}
	return answers
}

// add answers a request with a handler of its types.
func add[Asked, Answered any](answers map[string]Answer, request Request[Asked, Answered], handle func(Asked) (Answered, error)) {
	answers[string(request)] = On(request, handle)
}

// initialized answers initialize with the protocol's version, giving the settings to initialize.
func initialized(initialize Initialize) Answer {
	return func(params json.RawMessage) (any, error) {
		if initialize != nil {
			var asked InitializeParams
			// unreadable params mean no settings: the version answered tells Coddy if the protocol matches
			_ = json.Unmarshal(params, &asked)
			initialize(asked.Settings)
		}
		return InitializeResult{ProtocolVersion: ProtocolVersion}, nil
	}
}
