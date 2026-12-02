// Package versioncontrol is what Coddy asks of a project's version control, and the words it asks
// in. Git, in versioncontrol/git, is the built-in one; a plugin can give another.
package versioncontrol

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

// letters are the one-letter marks git gives the statuses; Unchanged has none.
var letters = [...]string{Added: "A", Modified: "M", Deleted: "D", Renamed: "R", Copied: "C", TypeChanged: "T"}

// Letter is the one-letter mark git gives a status.
func (status Status) Letter() string { return letters[status] }

// words are the statuses as people read them; Unchanged has none.
var words = [...]string{Added: "Added", Modified: "Modified", Deleted: "Deleted", Renamed: "Renamed", Copied: "Copied", TypeChanged: "Type changed"}

// Word is how a file changed, in a word: "Added", "Renamed".
func (status Status) Word() string { return words[status] }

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
	for status, mark := range letters {
		if mark != "" && mark[0] == letter {
			return Status(status)
		}
	}
	return Modified
}
