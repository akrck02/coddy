package workspace

// FileReference names a file of the workspace: its project's index and its path in it.
type FileReference struct {
	Project int
	Path    string
}
