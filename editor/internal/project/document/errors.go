package document

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// ChangedOnDisk is a file changed on disk after it was read: saving would lose that.
	ChangedOnDisk = failure.Define("document.changed-on-disk", "the file changed on disk since it was read")
	// NotSaved is a file that could not be written.
	NotSaved = failure.Define("document.not-saved", "the file could not be saved")
	// OutsideTheProject is a path that leads out of its project, as "../other" does.
	OutsideTheProject = failure.Define("document.outside-the-project", "the path leads outside its project")
	// DanglingLink is a link to nothing: saving would write over the link.
	DanglingLink = failure.Define("document.dangling-link", "the file is a link to a file that does not exist")
	// TooLarge is a file too large to show.
	TooLarge = failure.Define("document.too-large", "the file is too large to show")
)
