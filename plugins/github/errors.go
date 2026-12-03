package main

import "github.com/akrck02/go-renderer/failure"

// The codes of the plugin's errors.
var (
	// CommandFailed is gh not installed, not logged in, or outside a GitHub repository.
	CommandFailed = failure.Define("github.command-failed", "gh could not read the repository")
	// UnreadableAnswer is an answer of gh that is not the JSON asked for.
	UnreadableAnswer = failure.Define("github.unreadable-answer", "gh answered in a form this plugin does not know")
)
