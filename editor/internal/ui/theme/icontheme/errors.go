package icontheme

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// NotAFile is a file of icon themes that is not JSON in Zed's form, or is not there to read;
	// the details hold the file.
	NotAFile = failure.Define("icontheme.not-a-file", "the file is not an icon theme file of Zed's")
	// NoThemes is an icon theme file that lists no icon theme under "themes".
	NoThemes = failure.Define("icontheme.no-themes", `the file lists no icon theme under "themes"`)
)
