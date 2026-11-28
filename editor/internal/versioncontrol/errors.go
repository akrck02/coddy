package versioncontrol

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// UnreadableDiff is a diff whose hunk headers are written in a form this package does not know.
	UnreadableDiff = failure.Define("versioncontrol.unreadable-diff", "the diff is not in a form this reader knows")
)
