package datafolder

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// BadModel is a model of the projects, exported by the server, that could not be read or kept.
	BadModel = failure.Define("datafolder.bad-model", "the model of the projects could not be kept")
)
