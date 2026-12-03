package install

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// NotFound is a program that is not installed: not on the PATH, nor where installers put them.
	NotFound = failure.Define("install.not-found", "the program is not installed")
	// Failed is an install command that could not run, or ended with an error.
	Failed = failure.Define("install.install-failed", "the program could not be installed")
)
