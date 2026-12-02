// Package navigation goes to a name of the file open: its Navigator asks the file's server where it
// is declared and goes there, back and forth on the trail (its part trail), shows the server's card
// of it, and hands a search of its uses to usesearch. It reads the viewer and the fleet it is
// given, and asks the window through its Host only what the window alone does.
package navigation

import (
	"os"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// RequestWait is how long a request waits for its answer: jdtls may read a big workspace for minutes.
const RequestWait = 3 * time.Minute

// Asking is what a request about the file open needs: its server, path, text and the text's version.
type Asking struct {
	Client  *languageserver.Client
	Path    string
	Text    string
	Version int
}

// TellFirst sends the file's text as the request saw it, on the request's goroutine, so the server
// has it before the request; a text sent already is not sent again.
func (asked Asking) TellFirst() {
	_ = asked.Client.Tell(asked.Path, asked.Text, asked.Version) // a server that stopped answers the request with its error
}

// OpenFor opens a file on a server for a question, and returns what closes it after.
func OpenFor(client *languageserver.Client, path string) func() {
	if client.IsOpen(path) {
		return func() {}
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return func() {} // a file gone is asked about unopened: the server answers nothing
	}
	_ = client.Tell(path, string(text), 1)   // as above, the question tells whether it worked
	return func() { _ = client.Close(path) } // closing a file of a server that stopped changes nothing
}

// Question is a name asked about: the name, the place asked at, its file's server, and the
// project the name was asked in.
type Question struct {
	Name  string
	Home  int
	Asked Asking
	At    languageserver.Position
}

// Waiting is the server a question waits for while it still reads the projects, to say so until
// the answer comes.
type Waiting struct {
	client *languageserver.Client
}

// For waits for a server's answer, when it still reads the projects.
func (waiting *Waiting) For(client *languageserver.Client) {
	waiting.client = nil
	if !client.Ready() {
		waiting.client = client
	}
}

// Done says the answer came.
func (waiting *Waiting) Done() { waiting.client = nil }

// Server is the server waited for, nil when none is or it has read the projects.
func (waiting *Waiting) Server() *languageserver.Client {
	if waiting.client == nil || waiting.client.Ready() {
		return nil
	}
	return waiting.client
}
