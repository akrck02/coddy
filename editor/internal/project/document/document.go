// Package document is a file opened from a project: its two sides, coloured, its diff, and saving it.
package document

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// largestShown is the largest file read into the viewer.
const largestShown = 16 << 20 // bytes

// Document is a file opened for reading: both sides of the development, coloured, and its diff.
type Document struct {
	Project string // the project's path
	Path    string
	Change  versioncontrol.Change
	Changed bool

	Language string
	OldLines []highlight.Line          // as it was at the base (empty for a new file)
	NewLines []highlight.Line          // as it is now (empty for a deleted file)
	Diff     []versioncontrol.DiffLine // every line of both sides, when it changed

	Binary bool
	Error  error // why the file cannot be shown

	// Editable: read from disk as UTF-8. Text is then the file as read, and Stamp lets a save
	// notice it changed since.
	Editable bool
	Text     string
	Stamp    Stamp
	// Missing: read from disk, where the file is no longer
	Missing bool
}

// Open reads a file of a project as it is now and, if changed, at the base, with its diff.
func Open(project *project.Project, path string, workingTree bool) *Document {
	document := &Document{Project: project.Path, Path: path}
	workingTree = project.Comparison(workingTree).OnDisk() // a pull request's head is not on disk
	change, changed := project.ChangeOf(path)
	document.Change, document.Changed = change, changed && project.MergeBase != ""

	newContent, newError := readCurrent(project, path, workingTree, change)
	if document.Changed && change.Status == versioncontrol.Deleted {
		newContent, newError = nil, nil
	}
	if newError != nil {
		document.Error = newError
	}
	document.Missing = workingTree && (errors.Is(newError, fs.ErrNotExist) || (document.Changed && change.Status == versioncontrol.Deleted))
	oldContent := document.readBase(project)
	if versioncontrol.IsBinary(newContent) || versioncontrol.IsBinary(oldContent) {
		document.Binary = true
		return document
	}
	if len(newContent) > largestShown || len(oldContent) > largestShown {
		document.Error = TooLarge
		return document
	}
	sample := newContent
	if len(sample) == 0 {
		sample = oldContent
	}
	document.keepForEditing(newContent, newError == nil && (workingTree || change.Untracked))
	document.Language = highlight.Language(path, asText(sample))
	document.NewLines = highlight.Lines(path, asText(newContent))
	document.OldLines = highlight.Lines(change.OldPath, asText(oldContent))
	if document.Changed {
		document.Diff = document.diffLines(project, workingTree)
	}
	return document
}

// readBase reads the file at the base, when it changed and was there.
func (document *Document) readBase(project *project.Project) []byte {
	if !document.Changed || document.Change.Status == versioncontrol.Added {
		return nil
	}
	content, err := project.Control.ReadAt(project.Path, project.MergeBase, document.Change.OldPath)
	if err != nil && document.Error == nil {
		document.Error = err
	}
	return content
}

func (document *Document) keepForEditing(content []byte, fromDisk bool) {
	deleted := document.Changed && document.Change.Status == versioncontrol.Deleted
	if !fromDisk || deleted || !utf8.Valid(content) {
		return
	}
	document.Editable, document.Text = true, string(content)
	document.Stamp = Stamp{Exists: true, Hash: sha256.Sum256(content)}
}

// readCurrent reads a file on disk, or at the last commit (or Head) when the disk is left out.
func readCurrent(project *project.Project, path string, workingTree bool, change versioncontrol.Change) ([]byte, error) {
	if workingTree || change.Untracked {
		return versioncontrol.ReadOnDisk(project.Path, path)
	}
	return project.Control.ReadAt(project.Path, project.Comparison(false).Last(), path)
}

// diffLines is the version control's diff, or one made here for a file on only one side.
func (document *Document) diffLines(project *project.Project, workingTree bool) []versioncontrol.DiffLine {
	switch {
	case document.Change.Status == versioncontrol.Added || document.Change.Untracked:
		return onlyOneSide(len(document.NewLines), versioncontrol.Insertion)
	case document.Change.Status == versioncontrol.Deleted:
		return onlyOneSide(len(document.OldLines), versioncontrol.Removal)
	}
	diff, err := project.Control.Diff(project.Path, project.Comparison(workingTree), document.Change)
	if err != nil {
		document.Error = err
		return nil
	}
	if diff.Binary {
		document.Binary = true
	}
	return diff.Lines
}

func onlyOneSide(count int, kind versioncontrol.LineKind) []versioncontrol.DiffLine {
	lines := make([]versioncontrol.DiffLine, count)
	for index := range lines {
		lines[index].Kind = kind
		if kind == versioncontrol.Insertion {
			lines[index].NewNumber = index + 1
		} else {
			lines[index].OldNumber = index + 1
		}
	}
	return lines
}

// asText reads bytes as UTF-8, or else Latin-1, which older Java files use and any byte is valid in.
func asText(content []byte) string {
	if utf8.Valid(content) {
		return string(content)
	}
	runes := make([]rune, len(content))
	for index, character := range content {
		runes[index] = rune(character)
	}
	return string(runes)
}

// Lines are a file's lines without their endings; none when it cannot be read.
func Lines(path string) []string {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lines := strings.Split(string(content), "\n")
	for index, line := range lines {
		lines[index] = strings.TrimSuffix(line, "\r")
	}
	return lines
}
