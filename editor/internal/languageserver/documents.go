package languageserver

import (
	"sync"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/sdk/jsonrpc"
)

// documents are the documents told to a server, with the version last sent of each.
type documents struct {
	conn     *jsonrpc.Conn
	telling  sync.Mutex // held while a document's text is sent, so texts go out in order
	lock     sync.Mutex
	versions map[string]int // the documents opened, by URI, with the version last sent
}

// Tell sends the server a document's text at a version that grows from 1 with each text. A text
// older than one already sent is dropped, so goroutines racing never leave the server on an old one.
func (told *documents) Tell(path, text string, version int) error {
	uri := FileURI(path)
	told.telling.Lock()
	defer told.telling.Unlock()
	told.lock.Lock()
	sent, open := told.versions[uri]
	if version <= sent {
		told.lock.Unlock()
		return nil
	}
	told.versions[uri] = version
	told.lock.Unlock()
	if open {
		return told.conn.Notify("textDocument/didChange", map[string]any{
			"textDocument":   map[string]any{"uri": uri, "version": version},
			"contentChanges": []map[string]string{{"text": text}},
		})
	}
	return told.conn.Notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": uri, "languageId": language.ServerLanguageOf(path), "version": version, "text": text,
	}})
}

// IsOpen tells whether a document was told to the server.
func (told *documents) IsOpen(path string) bool {
	told.lock.Lock()
	defer told.lock.Unlock()
	_, open := told.versions[FileURI(path)]
	return open
}

// CloseOlder closes a document told to the server, unless a newer text of it than version was told
// since: a file left for another closes, but not when it was opened again meanwhile.
func (told *documents) CloseOlder(path string, version int) error {
	told.lock.Lock()
	sent, open := told.versions[FileURI(path)]
	told.lock.Unlock()
	if !open || sent > version {
		return nil
	}
	return told.Close(path)
}

// Close tells the server a document told to it is no longer open: it reads it from disk again.
func (told *documents) Close(path string) error {
	uri := FileURI(path)
	told.telling.Lock()
	defer told.telling.Unlock()
	told.lock.Lock()
	_, open := told.versions[uri]
	delete(told.versions, uri)
	told.lock.Unlock()
	if !open {
		return nil
	}
	return told.conn.Notify("textDocument/didClose", map[string]any{"textDocument": map[string]any{"uri": uri}})
}
