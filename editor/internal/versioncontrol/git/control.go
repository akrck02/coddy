package git

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// Control is git as a version control, with every power: its history, its counts of lines, its
// content ids, its search and its fetch of a pull request.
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

func (control) Branch(folder string) (string, error) { return CurrentBranch(folder), nil }

func (control) DefaultBase(folder string) (string, error) { return DefaultBase(folder), nil }

func (control) Files(stop context.Context, folder string) ([]string, error) {
	return TrackedAndNewFiles(stop, folder)
}

func (control) Changes(stop context.Context, folder string, comparison versioncontrol.Comparison) ([]versioncontrol.Change, error) {
	return Changes(stop, folder, comparison)
}

func (control) ReadAt(folder, revision, path string) ([]byte, error) {
	return ReadAtRevision(folder, revision, path)
}

func (control) Diff(folder string, comparison versioncontrol.Comparison, change versioncontrol.Change) (versioncontrol.FileDiff, error) {
	return Diff(folder, comparison, change)
}

func (control) HasRevision(folder, revision string) bool { return RefExists(folder, revision) }

func (control) MergeBase(folder, head, base string) (string, error) {
	return MergeBase(folder, head, base)
}

func (control) CommitsAhead(folder, mergeBase, head string) int {
	return CommitsAhead(folder, mergeBase, head)
}

func (control) CountLines(stop context.Context, folder string, comparison versioncontrol.Comparison) (map[string]versioncontrol.LineCounts, error) {
	return CountLines(stop, folder, comparison)
}

func (control) ContentIDs(stop context.Context, folder, revision string) (map[string]string, error) {
	return BlobsAt(stop, folder, revision)
}

func (control) Search(stop context.Context, folder, text string, options versioncontrol.SearchOptions) ([]versioncontrol.Hit, error) {
	return Grep(stop, folder, text, options)
}

func (control) Fetch(stop context.Context, folder, head, base string) (string, string, error) {
	return Fetch(stop, folder, head, base)
}
