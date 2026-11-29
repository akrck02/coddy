package languageserver

import (
	"context"
	"os"
	"os/exec"
	"time"

	"github.com/akrck02/coddy/editor/internal/install"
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
	index   string // the folder named in its Server.Index.Option, "" for none
	home    Home   // a home of its own for its build tool, for a server with Import.OwnHome
	report
	documents
	standIns standIns
	// followsFolders: the server follows workspace folders changed while it runs
	followsFolders bool
}

// Launch is where a server starts, and what it is given besides what its Server declares.
type Launch struct {
	Root    string // its root, or "" for one per window, which reads Folders
	Folders []string
	// DataFolder is where it may keep its data, for a server with a Server.DataFlag
	DataFolder string
	// IndexFolder is the folder named in its Server.Index.Option, "" for none
	IndexFolder string
	// StandIns are folders given to the server in place of projects, by project; it reads each
	// with the build tool of its Server.Import.Models
	StandIns map[string]string
	// Home is a home of its own for its build tool, for a server with Server.Import.OwnHome; nil
	// leaves it the person's
	Home Home
	// OnChange, when not nil, is called each time what the server says of itself changes; it
	// must not block
	OnChange func()
}

// newClient is a client of a server not started yet.
func newClient(server Server, launch Launch) *Client {
	client := &Client{Server: server, Root: launch.Root, exited: make(chan struct{}), data: launch.DataFolder, index: launch.IndexFolder, home: launch.Home,
		documents: documents{versions: map[string]int{}}, standIns: launch.StandIns}
	client.report.start(launch.OnChange, len(launch.StandIns))
	if (server.Ready.Status == "" || server.StatusMethod == "") && !server.Ready.AfterWork {
		client.report.becomeReady()
	}
	return client
}

// Start runs a server where launch says and initializes it.
func Start(requestContext context.Context, server Server, launch Launch) (*Client, error) {
	path, err := Find(server)
	if err != nil {
		return nil, err
	}
	command := commandOf(path, server, launch)
	command.Dir = firstOf(launch.Root, launch.Folders)
	input, _ := command.StdinPipe()
	output, _ := command.StdoutPipe()
	if err := command.Start(); err != nil {
		return nil, failure.Wrap(ServerNotFound, server.Name, err)
	}
	client := newClient(server, launch)
	client.command = command
	client.conn = jsonrpc.NewConn(output, input, client.handle)
	client.documents.conn = client.conn
	go func() {
		_ = command.Wait() // how the server ended is told by its output and exited, not by its status
		close(client.exited)
	}()
	if err := client.initialize(requestContext, launch.Root, launch.Folders); err != nil {
		client.kill()
		return nil, err
	}
	if server.Ready.AfterWork {
		go client.readyWithoutWork()
	}
	return client, nil
}

// Execute asks the server to run one of its commands, by workspace/executeCommand.
func (client *Client) Execute(requestContext context.Context, command string, arguments ...any) error {
	return client.conn.Call(requestContext, "workspace/executeCommand", map[string]any{"command": command, "arguments": arguments}, nil)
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
	client.StopDaemons()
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

// commandOf is the command that runs a server, with its data folder, memory and Gradle home.
func commandOf(path string, server Server, launch Launch) *exec.Cmd {
	dataFolder := launch.DataFolder
	arguments := append([]string(nil), server.Arguments...)
	if server.DataFlag != "" && dataFolder != "" {
		arguments = append(arguments, server.DataFlag, dataFolder)
	}
	environment := append(os.Environ(), server.Environment...)
	if ownsHome(server, launch.Home, dataFolder) {
		environment = append(environment, launch.Home.Prepare(dataFolder)...)
	}
	switch {
	case server.Memory.Most != "" && server.Memory.Flag != "":
		arguments = append(arguments, server.Memory.Flag+server.Memory.Most)
	case server.Memory.Most != "" && server.Memory.Variable != "":
		environment = append(environment, server.Memory.Variable+"=-Xmx"+server.Memory.Most)
	}
	command := exec.Command(path, arguments...)
	command.Env = environment
	return command
}

// firstOf is the root, or the first folder when there is no root.
func firstOf(root string, folders []string) string {
	if root == "" && len(folders) > 0 {
		return folders[0]
	}
	return root
}

// Find is where a server's command is: on the PATH, or where installers put install.
func Find(server Server) (string, error) {
	path, err := install.Find(server.Command)
	if err != nil {
		return "", failure.Wrap(ServerNotFound, server.Name, err)
	}
	return path, nil
}

// waitReady waits for the server to read the projects, since it answers nothing before.
func (client *Client) waitReady(requestContext context.Context) error {
	select {
	case <-client.report.ready:
		return nil
	case <-requestContext.Done():
		return failure.Wrap(jsonrpc.RequestFailed, "waiting for "+client.Server.Name+" to read the projects", requestContext.Err())
	case <-client.conn.Done():
		return failure.Wrap(jsonrpc.Stopped, client.Server.Name, client.conn.Err())
	}
}

// workGrace is how long a Ready.AfterWork server may take to begin work: kotlin-lsp took up to 24 s.
const workGrace = 45 * time.Second

// readyWithoutWork makes a Ready.AfterWork server ready when it begins no work within workGrace.
func (client *Client) readyWithoutWork() {
	timer := time.NewTimer(workGrace)
	defer timer.Stop()
	select {
	case <-client.exited:
		return
	case <-timer.C:
	}
	if !client.report.begun() {
		client.report.becomeReady()
	}
}

// A server that imports builds may get a home of its own for their build tool, so the reader can
// stop the tool's daemons without touching those of the person's builds or IDE.

// Home is a home of its own for the build tool a server imports with (Gradle's, from language/jvm/gradle).
type Home interface {
	// Prepare makes the home in a server's data folder and gives the environment pointing at it;
	// nil on failure.
	Prepare(dataFolder string) []string
	// StopDaemons stops the home's daemons and tells how many it stopped.
	StopDaemons(dataFolder string) int
	Daemons(dataFolder string) int
}

// importSettle is how long a server must be idle to be settled: an import may pause between steps.
const importSettle = 20 * time.Second

// Daemons is how many daemons of the server's own build tool home run now; 0 when it has no home.
func (client *Client) Daemons() int {
	if !ownsHome(client.Server, client.home, client.data) {
		return 0
	}
	return client.home.Daemons(client.data)
}

// StopDaemons stops the daemons of the server's own build tool home, and tells how many it
// stopped; 0 when it has no home.
func (client *Client) StopDaemons() int {
	if !ownsHome(client.Server, client.home, client.data) {
		return 0
	}
	return client.home.StopDaemons(client.data)
}

// ownsHome tells whether a server is given a home of its own for its build tool.
func ownsHome(server Server, home Home, dataFolder string) bool {
	return server.Import.OwnHome && home != nil && dataFolder != ""
}
