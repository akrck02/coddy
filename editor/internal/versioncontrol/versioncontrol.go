package versioncontrol

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// VersionControl is what every version control gives: the branch, a base to compare with, the
// files, the changes and both sides of a file. Optional powers (History, Counter, Fingerprinter,
// Searcher, Fetcher, FolderLister, StateStamper) are interfaces of their own, as not every version control has them.
type VersionControl interface {
	// Branch is the name of what is checked out.
	Branch(folder string) (string, error)
	// DefaultBase is the revision to compare against when the person chose none, "" for none.
	DefaultBase(folder string) (string, error)
	// Files are every tracked file and every untracked one not ignored.
	Files(stop context.Context, folder string) ([]string, error)
	// Changes are the files changed between the comparison's base and the disk or last commit.
	Changes(stop context.Context, folder string, comparison Comparison) ([]Change, error)
	// ReadAt is a file's content at a revision, such as LastCommit.
	ReadAt(folder, revision, path string) ([]byte, error)
	// Diff is a changed file's lines, numbered on both sides.
	Diff(folder string, comparison Comparison, change Change) (FileDiff, error)
}

// History is a version control that knows how its commits descend from each other. Without it the
// base is the merge base, and no commits are counted.
type History interface {
	// HasRevision tells whether a revision, such as a branch's name, is known.
	HasRevision(folder, revision string) bool
	// MergeBase is the last commit head and base share.
	MergeBase(folder, head, base string) (string, error)
	// CommitsAhead is how many commits head has that mergeBase does not.
	CommitsAhead(folder, mergeBase, head string) int
}

// Counter is a version control that counts the lines each changed file adds and removes.
type Counter interface {
	CountLines(stop context.Context, folder string, comparison Comparison) (map[string]LineCounts, error)
}

// Fingerprinter is a version control that names each file's text at a revision. Without it, a
// file viewed in a commit stays viewed until the base changes.
type Fingerprinter interface {
	ContentIDs(stop context.Context, folder, revision string) (map[string]string, error)
}

// Searcher is a version control that searches faster than reading every file.
type Searcher interface {
	Search(stop context.Context, folder, text string, options SearchOptions) ([]Hit, error)
}

// Fetcher is a version control that brings in a pull request's head and base without checking them out.
type Fetcher interface {
	Fetch(stop context.Context, folder, head, base string) (headCommit, baseRevision string, err error)
}

// FolderLister is a version control that tells the folders it neither tracks nor ignores, as a
// folder just made, even empty: the files it lists tell every other folder worth watching.
type FolderLister interface {
	// UntrackedFolders are those folders, as slash paths in folder, every one: those inside one
	// too, but never one it ignores nor any inside that.
	UntrackedFolders(stop context.Context, folder string) ([]string, error)
}

// StateStamper is a version control that keeps its state in folders of its own, as git's .git: a
// commit, a checkout or a staging writes there, and so may its own reads, as git's index.
type StateStamper interface {
	// StateFolders are the folders holding a folder's state, each to be watched without its
	// subfolders; nil when they cannot be read.
	StateFolders(folder string) []string
	// StateStamp names the state those folders hold now, leaving out what changes without meaning,
	// such as locks, and tells when the newest of it was written; "" when it cannot be read.
	StateStamp(folders []string) (stamp string, newest time.Time)
}

// ReadOnDisk reads a project's file as it is on disk now, whatever the version control.
func ReadOnDisk(folder, path string) ([]byte, error) {
	return os.ReadFile(filepath.Join(folder, filepath.FromSlash(path)))
}

// LineCounts is how many lines a change adds and removes; a binary file has none.
type LineCounts struct {
	Added, Removed int
	Binary         bool
}
