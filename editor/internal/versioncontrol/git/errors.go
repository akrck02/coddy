package git

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// CommandNotReadOnly is a git command not on the read-only list, which keeps repositories unchanged.
	CommandNotReadOnly = failure.Define("git.command-not-read-only", "the git command is not on the read-only list")
	// CommandFailed is git's own failure; the details hold the command and what git said.
	CommandFailed = failure.Define("git.command-failed", "git could not do what was asked")
)
