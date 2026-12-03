// Package review is the review mode: only the changed files, opened on their diffs, each marked
// as viewed once read.
package review

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/akrck02/coddy/editor/internal/configuration"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/go-renderer/failure"
)

// Reviewed remembers the files marked as viewed by their text, so a file that changes again is
// not viewed; it is kept in a file of the reader's own, never in the repositories. Like the mode
// that holds it, it is only touched from the interface's goroutine.
type Reviewed struct {
	path   string
	marked map[string]map[string]string // repository → file → the fingerprint it was viewed at
	// edits counts the files marked or unmarked, for what is counted from the marks to know when
	// to count again
	edits int
}

// OpenReviewed reads what was viewed from a file; a missing or unreadable file starts empty, and
// an empty path keeps nothing on disk.
func OpenReviewed(path string) *Reviewed {
	reviewed := &Reviewed{path: path, marked: map[string]map[string]string{}}
	if path == "" {
		return reviewed
	}
	if content, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(content, &reviewed.marked) // a damaged file starts empty, as a missing one does
	}
	if reviewed.marked == nil {
		reviewed.marked = map[string]map[string]string{}
	}
	return reviewed
}

// DefaultReviewedPath is where the viewed files are kept, in the user's configuration folder.
func DefaultReviewedPath() string {
	return configuration.Path("reviewed.json")
}

// IsViewed tells whether a changed file was viewed as its text is now.
func (reviewed *Reviewed) IsViewed(project *project.Project, path string) bool {
	fingerprint, known := project.Fingerprints[path]
	if !known {
		return false
	}
	return reviewed.marked[project.Path][path] == fingerprint
}

// SetViewed marks a changed file as viewed, or not, and keeps it.
func (reviewed *Reviewed) SetViewed(project *project.Project, path string, viewed bool) error {
	fingerprint, known := project.Fingerprints[path]
	if !known {
		return nil
	}
	reviewed.edits++
	files := reviewed.marked[project.Path]
	if files == nil {
		files = map[string]string{}
		reviewed.marked[project.Path] = files
	}
	if viewed {
		files[path] = fingerprint
	} else {
		delete(files, path)
	}
	content, err := json.MarshalIndent(reviewed.marked, "", "  ")
	if err != nil {
		return failure.Wrap(MarksNotKept, reviewed.path, err)
	}
	if reviewed.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(reviewed.path), 0o755); err != nil {
		return failure.Wrap(MarksNotKept, reviewed.path, err)
	}
	if err := os.WriteFile(reviewed.path, content, 0o644); err != nil {
		return failure.Wrap(MarksNotKept, reviewed.path, err)
	}
	return nil
}

// Edits counts the files marked or unmarked so far: what is counted from the marks is counted
// again when it changes.
func (reviewed *Reviewed) Edits() int { return reviewed.edits }

// Progress counts a project's changed files viewed so far.
func (reviewed *Reviewed) Progress(project *project.Project) (viewed, total int) {
	for _, change := range project.Changes {
		if reviewed.IsViewed(project, change.Path) {
			viewed++
		}
	}
	return viewed, len(project.Changes)
}
