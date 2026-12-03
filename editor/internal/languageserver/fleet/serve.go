package fleet

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/text"
)

// OpenFile is the file a person has open. Path is "" when no server can be told of it.
type OpenFile struct {
	Project  string // the project's folder, "" for none
	Path     string
	Document *document.Document
	Buffer   *text.Buffer // what edits it, nil while it is not edited
}

// Text is the text of the file open, edits included; it is built whole, so call it only to send it.
func (open OpenFile) Text() string {
	if open.Buffer == nil {
		return open.Document.Text
	}
	return open.Buffer.Text()
}

// told is the text of a file a server was told, and the version it was told at.
type told struct {
	path    string
	text    document.TextVersion
	version int
}

// toldOf is what the file open is made of now, to compare with what was told.
func toldOf(open OpenFile) told {
	return told{path: open.Path, text: document.VersionOf(open.Document, open.Buffer)}
}

// served is the server that reads a file and the Key it runs under; found is false when none does.
type served struct {
	server languageserver.Server
	key    string
	found  bool
}

// serverFor is the server for a file of a project, and the Key it runs under, when one reads it.
// Both are kept by path, as Serve asks each frame and finding a root reads the disk.
func (fleet *Fleet) serverFor(project, path string) (server languageserver.Server, key string, found bool) {
	if known, cached := fleet.served[path]; cached {
		return known.server, known.key, known.found
	}
	server, found = languageserver.ServerFor(fleet.table, language.ServerLanguageOf(path))
	if found {
		root := server.RootOf(project, path)
		key = Key(server, root)
		running := fleet.at(key) // named here: a key is never split back, as a name and a root may hold spaces
		running.name, running.root = server.Name, root
	}
	fleet.served[path] = served{server: server, key: key, found: found}
	return server, key, found
}

// usable tells whether a server can run: it is installed and did not fail.
func (standing *standing) usable() bool {
	return !standing.missing && standing.failed == ""
}

// Serve starts the server of the file open if needed and tells it the file's text when it changed,
// giving the server and the version told. It runs every frame and costs nothing when nothing changed.
func (fleet *Fleet) Serve(open OpenFile) (*languageserver.Client, int) {
	fleet.sight.open = open.Project
	if open.Path == "" {
		return nil, 0
	}
	server, key, found := fleet.serverFor(open.Project, open.Path)
	if !found || !fleet.standingOf(server.Name).usable() {
		return nil, 0
	}
	running := fleet.at(key)
	client := running.client
	if client == nil {
		// not while projects load: a server for the whole window would miss the unread ones
		if !running.starting && !running.resting && !fleet.loading() {
			fleet.Start(server, running.root, key, open.Project)
		}
		return nil, 0
	}
	if server.OnePerWindow {
		fleet.followSight(client, server, key)
	}
	return client, fleet.tell(client, running, open)
}

// tell sends a running server the file open when its text changed, and gives the version told.
func (fleet *Fleet) tell(client *languageserver.Client, running *place, open OpenFile) int {
	now, last := toldOf(open), running.told
	if now.path == last.path && now.text == last.text {
		return last.version
	}
	text := open.Text()
	fleet.toldVersion++
	now.version = fleet.toldVersion
	running.told = now
	fleet.work.Run("", func(context.Context) func() {
		if last.path != "" && last.path != now.path {
			_ = client.CloseOlder(last.path, last.version) // a server that stopped meanwhile has nothing open to close
		}
		_ = client.Tell(now.path, text, now.version) // an older text, sent late, is dropped
		return nil
	})
	return now.version
}

// Asked is the running server of the file open and the version told, or why there is none. waking
// starts a resting server again.
func (fleet *Fleet) Asked(open OpenFile, waking bool) (*languageserver.Client, int, string) {
	server, key, found := languageserver.Server{}, "", false
	if open.Path != "" {
		server, key, found = fleet.serverFor(open.Project, open.Path)
	}
	if found && waking {
		fleet.Wake(key)
	}
	switch {
	case !found:
		return nil, 0, "No language server reads this file"
	case fleet.standingOf(server.Name).missing:
		return nil, 0, server.Name + " is not installed: " + server.Install
	case fleet.standingOf(server.Name).failed != "":
		return nil, 0, server.Name + " did not start: " + fleet.standingOf(server.Name).failed
	}
	client, version := fleet.Serve(open)
	switch {
	case client != nil:
		return client, version, ""
	case fleet.loading():
		return nil, 0, server.Name + " starts once the projects are read"
	case fleet.at(key).resting:
		return nil, 0, server.Name + " is resting: follow a name to wake it"
	}
	return nil, 0, server.Name + " is starting: try again in a moment"
}

// ClientFor is the running server of a file, starting it when it is not, and its key; reads is
// false when no usable server reads the file.
func (fleet *Fleet) ClientFor(project, path string) (client *languageserver.Client, key string, reads bool) {
	server, key, found := fleet.serverFor(project, path)
	if !found || !fleet.standingOf(server.Name).usable() {
		return nil, "", false
	}
	fleet.Wake(key)
	running := fleet.at(key)
	client = running.client
	if client == nil && !running.starting && !fleet.loading() {
		fleet.Start(server, running.root, key, project)
	}
	return client, key, true
}
