package git

import "github.com/akrck02/coddy/editor/internal/versioncontrol"

// Control is git as a version control, with every optional power.
var Control = control{}

// Marker is what a git repository holds at its root.
const Marker = ".git"

type control struct{}

var (
	_ versioncontrol.VersionControl = Control
	_ versioncontrol.History        = Control
	_ versioncontrol.Counter        = Control
	_ versioncontrol.Fingerprinter  = Control
	_ versioncontrol.Searcher       = Control
	_ versioncontrol.Fetcher        = Control
)
