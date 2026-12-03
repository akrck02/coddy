package action

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// TakenID is an action given an ID another action of its catalog has; the details hold the ID.
	TakenID = failure.Define("action.id-taken", "another action has this ID")
	// Unknown is an ID no action of the catalog has; the details hold the ID.
	Unknown = failure.Define("action.unknown", "no action has this ID")
	// CannotActNow is an action asked for while it does not apply; the details hold its ID.
	CannotActNow = failure.Define("action.cannot-act-now", "the action cannot act now")
)
