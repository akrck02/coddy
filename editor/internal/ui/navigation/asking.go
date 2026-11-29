// Package navigation follows names through the code: asking a server about the file open, the
// declarations it gives and the libraries they lie in, hovers and the words under the caret. The
// uses of a name across projects are its part usesearch, and the way back its part trail. It
// imports no pane.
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
