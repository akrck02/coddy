package serverfiles

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// RecordNotKept is the record of the files language servers wrote, which could not be written.
	RecordNotKept = failure.Define("serverfiles.record-not-kept", "what the language servers wrote could not be kept")
)
