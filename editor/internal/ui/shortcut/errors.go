package shortcut

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// NotAChord is a text that names no keys Coddy knows; the details hold the text.
	NotAChord = failure.Define("shortcut.not-a-chord", "the text does not name a combination of keys")
)
