package languageserver

import (
	"context"
	"os/exec"
	"time"

	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

// Client is one language server running, started and initialized, and what it was told. It
// runs the process and speaks the protocol; what the server says of itself is its report, the
// documents and folders it was told are kept apart, each behind a lock of its own.
type Client struct {
	Server  Server
	Root    string // its root, or "" for one per window
	conn    *jsonrpc.Conn
	command *exec.Cmd
	exited  chan struct{} // closed once its process has ended
	data    string
	report
	documents
	folderSet
	models keptModels // for a server given its projects' models (models.go)
	// followsFolders: the server follows workspace folders changed while it runs
	followsFolders bool
	// lastReading is how long the previous reading took
	lastReading time.Duration
}

// newClient is a client of a server not started yet, in a root or for folders.
func newClient(server Server, root string, folders []string, dataFolder string, onChange func()) *Client {
	client := &Client{Server: server, Root: root, exited: make(chan struct{}), data: dataFolder,
		documents: documents{versions: map[string]int{}}, folderSet: folderSet{set: map[string]bool{}}}
	client.report.start(onChange)
	if server.keepsModels(dataFolder) && root == "" {
		client.models = chooseModels(dataFolder, server.Import.Models, server.Import.Help.Builds, folders)
	}
	if (server.Ready.Status == "" || server.StatusMethod == "") && !server.Ready.AfterWork {
		client.report.becomeReady()
	}
	return client
}

// Start runs a server in a root (or, with folders, for those workspace folders) and initializes
// it. dataFolder is where it may keep its index, for a server that asks for one. onChange, when
// not nil, is called each time what the server says of itself changes; it must not block.
func Start(requestContext context.Context, server Server, root string, folders []string, dataFolder string, onChange func()) (*Client, error) {
	path, err := Find(server)
	if err != nil {
		return nil, err
	}
	command := commandOf(path, server, dataFolder)
	command.Dir = firstOf(root, folders)
	input, _ := command.StdinPipe()
	output, _ := command.StdoutPipe()
	if err := command.Start(); err != nil {
		return nil, failure.Wrap(ServerNotFound, server.Name, err)
	}
	client := newClient(server, root, folders, dataFolder, onChange)
	client.command = command
	client.conn = jsonrpc.NewConn(output, input, client.handle)
	client.documents.conn = client.conn
	go func() {
		_ = command.Wait() // how the server ended is told by its output and exited, not by its status
		close(client.exited)
	}()
	if err := client.initialize(requestContext, root, folders); err != nil {
		client.kill()
		return nil, err
	}
	client.watch()
	return client, nil
}

// watch starts the goroutines that follow an initialized server while it runs.
func (client *Client) watch() {
	server := client.Server
	if server.ownsHome(client.data) {
		go client.releaseDaemons()
	}
	if server.Ready.AfterWork {
		go client.readyWithoutWork()
	}
	if len(client.models.toImport) > 0 {
		go client.keepModels()
	}
	if client.data != "" {
		client.lastReading = LastReading(client.data)
		go client.rememberReading()
	}
}

// Exited is closed once the server's process has ended.
func (client *Client) Exited() <-chan struct{} { return client.exited }

// Done is closed once the server has stopped.
func (client *Client) Done() <-chan struct{} { return client.conn.Done() }

// Stop asks the server to shut down and exit, and ends it if it has not within a moment.
func (client *Client) Stop() {
	requestContext, cancel := context.WithTimeout(context.Background(), stopWait)
	defer cancel()
	if client.conn.Call(requestContext, "shutdown", nil, nil) == nil {
		_ = client.conn.Notify("exit", nil) // a server that does not hear it is killed below
	}
	select {
	case <-client.exited:
	case <-requestContext.Done():
	}
	client.kill()
	if client.Server.ownsHome(client.data) {
		client.Server.Import.Help.Home.StopDaemons(client.data)
	}
}

// stopWait is how long a server gets to stop: jdtls saves its workspace then, and one killed early
// imports every Gradle project again next time.
const stopWait = 30 * time.Second

// kill ends the server's process, if it still runs.
func (client *Client) kill() {
	if client.command.Process != nil {
		_ = client.command.Process.Kill() // a process that already ended needs no killing
	}
}

// Process is the server's process number; 0 when it has none.
func (client *Client) Process() int {
	if client.command == nil || client.command.Process == nil {
		return 0
	}
	return client.command.Process.Pid
}

// DataFolder is the folder the server keeps its index in; "" when it has none.
func (client *Client) DataFolder() string { return client.data }
