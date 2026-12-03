package languageserver

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// ServerNotFound is a language server that is not installed: its command is not on the PATH.
	ServerNotFound = failure.Define("languageserver.server-not-found", "the language server is not installed")
)
