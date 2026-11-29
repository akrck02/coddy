package manifest

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// Invalid is a plugin.json that could not be read, or says too little to use. Its code keeps
	// the name it had before the package was split out: a plugin's state shows it.
	Invalid = failure.Define("plugins.bad-manifest", "the plugin's plugin.json could not be read")
)
