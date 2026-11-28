// Package versioncontrol is what Coddy asks of a project's version control, and the words it
// asks in: what happened to a file (Status, Change), what is compared (Comparison), a file's diff
// (FileDiff) and a line found (Hit). Git, in versioncontrol/git, is the built-in one; a plugin can
// give another. Powers only some have (counting lines, searching) are interfaces of their own.
package versioncontrol

import (
	"os"
	"path/filepath"
)

// Status is what happened to a file in a development.
type Status int

const (
	Unchanged Status = iota
	Added
	Modified
	Deleted
	Renamed
	Copied
	TypeChanged
)

// Letter is the one-letter mark git gives a status.
func (status Status) Letter() string {
	switch status {
	case Added:
		return "A"
	case Modified:
		return "M"
	case Deleted:
		return "D"
	case Renamed:
		return "R"
	case Copied:
		return "C"
	case TypeChanged:
		return "T"
	}
	return ""
}

// Change is a file a development added, changed, deleted or renamed.
type Change struct {
	Status  Status
	Path    string // where the file is now (where it was, for a deleted file)
	OldPath string // where it was at the base: differs from Path for a rename or a copy
	// Untracked is a new file git does not know about yet: it is only on disk.
	Untracked bool
}

// Comparison says what a development's changes are measured between.
type Comparison struct {
	MergeBase string
	// WorkingTree compares the base with the files on disk, so changes not committed yet count;
	// otherwise the base is compared with the last commit (HEAD).
	WorkingTree bool
	// Head, when not empty, is the commit compared with the base instead of the disk or the last
	// commit: the head of a pull request, which is not checked out.
	Head string
}

// LastCommit is the revision of the last commit checked out.
const LastCommit = "HEAD"

// Last is the commit the base is compared with when the disk is not: Head, or the last commit.
func (comparison Comparison) Last() string {
	if comparison.Head != "" {
		return comparison.Head
	}
	return LastCommit
}

// OnDisk tells whether the base is compared with the files on disk.
func (comparison Comparison) OnDisk() bool { return comparison.WorkingTree && comparison.Head == "" }

// StatusOf is the status a letter of git's stands for ("A", "M", "D", "R"…); any other is Modified.
func StatusOf(letter byte) Status {
	switch letter {
	case 'A':
		return Added
	case 'D':
		return Deleted
	case 'R':
		return Renamed
	case 'C':
		return Copied
	case 'T':
		return TypeChanged
	}
	return Modified
}

// ReadOnDisk reads a project's file as it is on disk now: the side of a comparison made with the
// disk, whatever the version control.
func ReadOnDisk(folder, path string) ([]byte, error) {
	return os.ReadFile(filepath.Join(folder, filepath.FromSlash(path)))
}
