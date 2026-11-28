package versioncontrol

import "context"

// VersionControl is what a project's version control must give for Coddy to list its changes and
// show a changed file's two sides. What only some can do (History, Counter, Fingerprinter,
// Searcher, Fetcher) is an interface of its own: Coddy checks for each and does without it.
type VersionControl interface {
	// Branch is the name of what is checked out.
	Branch(folder string) (string, error)
	// DefaultBase is the revision to compare against when the person chose none, "" for none.
	DefaultBase(folder string) (string, error)
	// Files are every file it knows and every new one it does not ignore.
	Files(stop context.Context, folder string) ([]string, error)
	// Changes are the files changed between the comparison's base and the disk or last commit.
	Changes(stop context.Context, folder string, comparison Comparison) ([]Change, error)
	// ReadAt is a file's content at a revision; LastCommit is the last commit.
	ReadAt(folder, revision, path string) ([]byte, error)
	// Diff is a changed file's lines, numbered on both sides.
	Diff(folder string, comparison Comparison, change Change) (FileDiff, error)
}

// History is a version control that knows how its commits descend from each other: it can check a
// base the person typed, find where a development left its base, and count the commits since.
// Without it the base itself is where the development left, and no commits are counted.
type History interface {
	// HasRevision tells whether a revision, such as a branch's name, is known.
	HasRevision(folder, revision string) bool
	// MergeBase is the last commit head and base share.
	MergeBase(folder, head, base string) (string, error)
	// CommitsAhead is how many commits head has that mergeBase does not.
	CommitsAhead(folder, mergeBase, head string) int
}

// Counter is a version control that counts the lines each changed file adds and removes. Without
// it the files show no counts, but for new ones, counted from their text.
type Counter interface {
	CountLines(stop context.Context, folder string, comparison Comparison) (map[string]LineCounts, error)
}

// Fingerprinter is a version control that names the text of each file at a revision: two files
// with the same name have the same text. Without it, a file marked as viewed in a commit stays
// viewed until the base changes, whatever its text.
type Fingerprinter interface {
	ContentIDs(stop context.Context, folder, revision string) (map[string]string, error)
}

// Searcher is a version control that finds the lines holding a text itself, faster than reading
// every file. Without it, Search reads the files.
type Searcher interface {
	Search(stop context.Context, folder, text string, options SearchOptions) ([]Hit, error)
}

// Fetcher is a version control that can bring in a pull request's head and base without checking
// them out, so a pull request can be reviewed.
type Fetcher interface {
	// Fetch gives the head's commit and the base's revision once both are on the machine.
	Fetch(stop context.Context, folder, head, base string) (headCommit, baseRevision string, err error)
}
