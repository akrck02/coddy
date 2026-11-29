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
	DrawMode       DrawMode
}

// Serve answers Coddy over standard input and output until Coddy closes them. The program must
// write nothing else to standard output: logs go to standard error.
func Serve(handlers Handlers) error { return ServeOver(os.Stdin, os.Stdout, handlers) }

// ServeOver is Serve over any reader and writer, for tests. Requests are answered one at a time,
// so handlers need no locks of their own.
func ServeOver(reader io.Reader, writer io.Writer, handlers Handlers) error {
	var oneAtATime sync.Mutex
	conn := jsonrpc.NewConn(reader, writer, func(method string, params json.RawMessage) (any, error) {
		oneAtATime.Lock()
		defer oneAtATime.Unlock()
		return resultOf(handlers, method, params)
	})
	<-conn.Done()
	if errors.Is(conn.Err(), io.EOF) {
		return nil // Coddy is done with the plugin
	}
	return conn.Err()
}

func resultOf(handlers Handlers, method string, params json.RawMessage) (any, error) {
	switch {
	case method == string(InitializeMethod):
		return initialized(handlers.Initialize, params)
	case method == string(RunActionMethod) && handlers.RunAction != nil:
		return answered(RunActionMethod, params, handlers.RunAction)
	case method == ModeFrameMethod && handlers.DrawMode != nil:
		return handlers.DrawMode(params)
	case handlers.ReviewSource != nil && (method == string(ReviewListMethod) || method == string(ReviewCommentsMethod)):
		return reviewResult(handlers.ReviewSource, method, params)
	case handlers.VersionControl != nil:
		return versionControlResult(handlers.VersionControl, method, params)
	}
	return nil, failure.Wrap(jsonrpc.UnknownMethod, method, nil)
}

func initialized(initialize Initialize, params json.RawMessage) (any, error) {
	if initialize != nil {
		var asked InitializeParams
		// unreadable params mean no settings: the version answered tells Coddy if the protocol matches
		_ = json.Unmarshal(params, &asked)
		initialize(asked.Settings)
	}
	return InitializeResult{ProtocolVersion: ProtocolVersion}, nil
}

func versionControlResult(control VersionControl, method string, params json.RawMessage) (any, error) {
	switch method {
	case string(BranchMethod):
		return answered(BranchMethod, params, func(asked FolderParams) (string, error) { return control.Branch(asked.Folder) })
	case string(DefaultBaseMethod):
		return answered(DefaultBaseMethod, params, func(asked FolderParams) (string, error) { return control.DefaultBase(asked.Folder) })
	case string(FilesMethod):
		return answered(FilesMethod, params, func(asked FolderParams) ([]string, error) { return control.Files(asked.Folder) })
	case string(ChangesMethod):
		return answered(ChangesMethod, params, control.Changes)
	case string(ReadMethod):
		return answered(ReadMethod, params, control.Read)
	case string(DiffMethod):
		return answered(DiffMethod, params, control.Diff)
	}
	return nil, failure.Wrap(jsonrpc.UnknownMethod, method, nil)
}

func reviewResult(source ReviewSource, method string, params json.RawMessage) (any, error) {
	if method == string(ReviewListMethod) {
		return answered(ReviewListMethod, params, func(asked FolderParams) ([]Review, error) { return source.List(asked.Folder) })
	}
	return answered(ReviewCommentsMethod, params, source.Comments)
}

// answered decodes a request's params and answers them with handle, which the compiler holds to
// the request's types.
func answered[Asked, Answer any](request Request[Asked, Answer], params json.RawMessage, handle func(Asked) (Answer, error)) (any, error) {
	var asked Asked
	if err := json.Unmarshal(params, &asked); err != nil {
		return nil, failure.Wrap(jsonrpc.BadMessage, string(request), err)
	}
	return handle(asked)
}
