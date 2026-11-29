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
	path        string
	document    *document.Document
	buffer      *text.Buffer
	editVersion int
	version     int
}

// toldOf is what the file open is made of now, to compare with what was told.
func toldOf(open OpenFile) told {
	now := told{path: open.Path, document: open.Document, buffer: open.Buffer}
	if open.Buffer != nil {
		now.editVersion = open.Buffer.Version()
	}
	return now
}

func (now told) sameText(last told) bool {
	return now.path == last.path && now.document == last.document && now.buffer == last.buffer &&
		now.editVersion == last.editVersion
}

// serverPlace is where a file's server runs: its root, and the Key it runs under there.
type serverPlace struct {
	root, key string
}

// serverFor is the server for a file of a project, and where it runs, when one reads it.
func (fleet *Fleet) serverFor(project, path string) (server languageserver.Server, place serverPlace, found bool) {
	server, found = languageserver.ServerFor(fleet.table, language.ServerLanguageOf(path))
	if !found {
		return languageserver.Server{}, serverPlace{}, false
	}
	place, known := fleet.roots[path]
	if !known {
		place.root = server.RootOf(project, path)
		place.key = Key(server, place.root)
		fleet.roots[path] = place
	}
	return server, place, true
}

// usable tells whether a server can run: it is installed and did not fail.
func (fleet *Fleet) usable(server languageserver.Server) bool {
	return !fleet.Missing(server.Name) && fleet.failed[server.Name] == ""
}

// Serve starts the server of the file open if needed and tells it the file's text when it changed,
// giving the server and the version told. It runs every frame and costs nothing when nothing changed.
func (fleet *Fleet) Serve(open OpenFile) (*languageserver.Client, int) {
	fleet.openProject = open.Project
	if open.Path == "" {
		return nil, 0
	}
	server, place, found := fleet.serverFor(open.Project, open.Path)
	if !found || !fleet.usable(server) {
		return nil, 0
	}
	key := place.key
	client := fleet.running[key]
	if client == nil {
		// not while projects load: a server for the whole window would miss the unread ones
		if !fleet.starting[key] && fleet.resting[key] == "" && !fleet.host.Loading() {
			fleet.Start(server, place.root, key, open.Project)
		}
		return nil, 0
	}
	if server.OnePerWindow {
		fleet.followSight(client, server, key)
	}
	return client, fleet.tell(client, key, open)
}

// tell sends a running server the file open when its text changed, and gives the version told.
func (fleet *Fleet) tell(client *languageserver.Client, key string, open OpenFile) int {
	now, last := toldOf(open), fleet.told[key]
	if now.sameText(last) {
		return last.version
	}
	text := open.Text()
	fleet.version++
	now.version = fleet.version
	fleet.told[key] = now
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
	server, place, found := languageserver.Server{}, serverPlace{}, false
	if open.Path != "" {
		server, place, found = fleet.serverFor(open.Project, open.Path)
	}
	if found && waking {
		fleet.Wake(place.key)
	}
	switch {
	case !found:
		return nil, 0, "No language server reads this file"
	case fleet.Missing(server.Name):
		return nil, 0, server.Name + " is not installed: " + server.Install
	case fleet.failed[server.Name] != "":
		return nil, 0, server.Name + " did not start: " + fleet.failed[server.Name]
	}
	client, version := fleet.Serve(open)
	switch {
	case client != nil:
		return client, version, ""
	case fleet.host.Loading():
		return nil, 0, server.Name + " starts once the projects are read"
	case fleet.resting[place.key] != "":
		return nil, 0, server.Name + " is resting: follow a name to wake it"
	}
	return nil, 0, server.Name + " is starting: try again in a moment"
}

// ClientFor is the running server of a file, starting it when it is not, and its key; reads is
// false when no usable server reads the file.
func (fleet *Fleet) ClientFor(project, path string) (client *languageserver.Client, key string, reads bool) {
	server, found := languageserver.ServerFor(fleet.table, language.ServerLanguageOf(path))
	if !found || !fleet.usable(server) {
		return nil, "", false
	}
	server, place, _ := fleet.serverFor(project, path)
	key = place.key
	fleet.Wake(key)
	client = fleet.running[key]
	if client == nil && !fleet.starting[key] && !fleet.host.Loading() {
		fleet.Start(server, place.root, key, project)
	}
	return client, key, true
}
