// Package versioncontrol is what Coddy asks of a project's version control, and the words it asks
// in. Git, in versioncontrol/git, is the built-in one; a plugin can give another.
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
	Status    Status
	Path      string // where it was, for a deleted file
	OldPath   string // differs from Path for a rename or a copy
	Untracked bool   // only on disk
}

// Comparison says what a development's changes are measured between.
type Comparison struct {
	MergeBase string
	// WorkingTree compares the base with the disk instead of the last commit.
	WorkingTree bool
	// Head, when set, is a pull request's head, compared instead of the disk or the last commit.
	Head string
}

// LastCommit is the revision of the last commit checked out.
const LastCommit = "HEAD"

// Last is the commit compared when the disk is not: Head, or the last commit.
func (comparison Comparison) Last() string {
	if comparison.Head != "" {
		return comparison.Head
	}
	return LastCommit
}

// OnDisk tells whether the base is compared with the files on disk.
func (comparison Comparison) OnDisk() bool { return comparison.WorkingTree && comparison.Head == "" }

// StatusOf is the status of a git letter ("A", "M", "D", "R"…); any other is Modified.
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

// ReadOnDisk reads a project's file as it is on disk now, whatever the version control.
func ReadOnDisk(folder, path string) ([]byte, error) {
	return os.ReadFile(filepath.Join(folder, filepath.FromSlash(path)))
}
