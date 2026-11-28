// Package codebase is the code of a project: its files, what changed since its base and through
// which version control, a file read or saved, its diff and its tree. It knows nothing about the screen.
package codebase

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"sort"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/failure"
)

// Project is one repository of the development.
type Project struct {
	Name string
	Path string

	Branch string
	// Base is the ref the development is compared against (origin/main, a tag, a commit), and
	// MergeBase the commit where the branch left it.
	Base      string
	MergeBase string
	Ahead     int // commits on the branch since it left the base
	// Head, when not empty, is the commit read instead of the files on disk or the last commit:
	// a pull request's, which is not checked out
	Head string

	Changes []versioncontrol.Change // sorted by path
	Files   []string                // every file, sorted
	// Counts are the lines each changed file adds and removes, by its path now.
	Counts map[string]versioncontrol.LineCounts
	// Fingerprints name each changed file's text as the development has it, so a file marked as
	// reviewed is seen again when it changes.
	Fingerprints map[string]string
	// ServerFiles are the files language servers wrote, left out of Changes (SortOut)
	ServerFiles []ServerFile

	changeIndex map[string]int

	// Control is the version control the project is read through.
	Control versioncontrol.VersionControl
	// Root is the path of the plain folder this project was found in, when that folder is a
	// project of its own and shows it in its tree; "" otherwise.
	Root string

	Loaded bool
	// Error is why the project was read only in part, with its code; nil when it was read whole
	Error error
}

// Comparison is what this project's changes are measured between.
func (project *Project) Comparison(workingTree bool) versioncontrol.Comparison {
	return versioncontrol.Comparison{MergeBase: project.MergeBase, WorkingTree: workingTree, Head: project.Head}
}

// ChangeOf is the change made to a file, if it changed.
func (project *Project) ChangeOf(path string) (versioncontrol.Change, bool) {
	index, changed := project.changeIndex[path]
	if !changed {
		return versioncontrol.Change{}, false
	}
	return project.Changes[index], true
}

// LoadOptions say how a project is read.
type LoadOptions struct {
	// Base, when not empty, is the ref to compare against instead of the project's default branch.
	Base string
	// WorkingTree counts the changes not committed yet.
	WorkingTree bool
	// Control reads the project: git, a plugin's, or a plain folder's. Without one the project
	// is not read (NoVersionControl).
	Control versioncontrol.VersionControl
	// Head, when not empty, is the commit compared with the base (a pull request's), instead of
	// the files on disk or the last commit. Only a version control that fetches pull requests
	// gives one.
	Head string
}

// LoadProject reads a project through its version control: its branch, its base, what changed
// and every file. It only reads. Its longest commands stop once stop is cancelled, and what they
// gave is then incomplete. What the version control cannot do (versioncontrol.History, Counter,
// Fingerprinter) is done without: no commits ahead, no counts of lines.
func LoadProject(stop context.Context, path string, options LoadOptions) *Project {
	project := &Project{Name: filepath.Base(path), Path: path, Control: options.Control, Head: options.Head, Loaded: true}
	control := options.Control
	if control == nil {
		project.Error = NoVersionControl
		return project
	}
	var err error
	if project.Branch, err = control.Branch(path); err != nil {
		project.Error = err
		return project
	}
	if project.Base, err = chooseBase(control, path, options.Base); err != nil {
		project.Error = err
	}
	files, err := control.Files(stop, path)
	if err != nil {
		project.Error = err
	}
	if project.Base == "" {
		project.Error = NoBase
		project.Files = sortedUnique(files)
		return project
	}
	if project.MergeBase, err = mergeBase(control, path, project.Comparison(false).Last(), project.Base); err != nil {
		project.Error = err
		project.Files = sortedUnique(files)
		return project
	}
	changes := project.loadChanges(stop, options.WorkingTree)
	// a file deleted by the development is no longer in the working tree, but it is still worth
	// finding in the tree to read what was removed
	for _, change := range changes {
		files = append(files, change.Path)
	}
	project.Files = sortedUnique(files)
	return project
}

// chooseBase is the base asked for when the version control knows it, else its default base;
// asking for one it does not know is told by BaseNotFound. A version control with no history
// takes the base asked for as it is.
func chooseBase(control versioncontrol.VersionControl, path, asked string) (string, error) {
	history, hasHistory := control.(versioncontrol.History)
	if asked != "" && (!hasHistory || history.HasRevision(path, asked)) {
		return asked, nil
	}
	base, err := control.DefaultBase(path)
	if err != nil {
		return "", err
	}
	if asked != "" {
		return base, failure.Wrap(BaseNotFound, asked, nil)
	}
	return base, nil
}

// mergeBase is where the development left its base: the base itself, for a version control with
// no history.
func mergeBase(control versioncontrol.VersionControl, path, head, base string) (string, error) {
	if history, found := control.(versioncontrol.History); found {
		return history.MergeBase(path, head, base)
	}
	return base, nil
}

// loadChanges reads what the development changed against its merge base and keeps it in the
// project: the commits ahead, the files changed, their counts of lines and their fingerprints. It
// returns the changes.
func (project *Project) loadChanges(stop context.Context, workingTree bool) []versioncontrol.Change {
	path, control := project.Path, project.Control
	comparison := project.Comparison(workingTree)
	if history, found := control.(versioncontrol.History); found {
		project.Ahead = history.CommitsAhead(path, project.MergeBase, comparison.Last())
	}
	changes, err := control.Changes(stop, path, comparison)
	if err != nil {
		project.Error = err
	}
	project.setChanges(changes)
	if counter, found := control.(versioncontrol.Counter); found {
		// counts that cannot be read leave the files without their +/− numbers; the changes still show
		project.Counts, _ = counter.CountLines(stop, path, comparison)
	}
	if project.Counts == nil {
		project.Counts = map[string]versioncontrol.LineCounts{}
	}
	project.Fingerprints = fingerprints(stop, project, comparison, changes)
	return changes
}

// ChangedPaths are the paths of the files the development changed, sorted.
func (project *Project) ChangedPaths() []string {
	paths := make([]string, len(project.Changes))
	for index, change := range project.Changes {
		paths[index] = change.Path
	}
	return paths
}

// TotalCounts adds up the lines the development adds and removes in this project.
func (project *Project) TotalCounts() (added, removed int) {
	for _, counts := range project.Counts {
		added += counts.Added
		removed += counts.Removed
	}
	return added, removed
}

// fingerprints names the text of each changed file: the content id the version control gives it
// in the last commit, or a hash of the file on disk when changes not committed yet count. Each
// starts with the base, so choosing another base starts the review again. New files the version
// control does not know are counted here too, as wholly added.
func fingerprints(stop context.Context, project *Project, comparison versioncontrol.Comparison, changes []versioncontrol.Change) map[string]string {
	repository, counts := project.Path, project.Counts
	result := make(map[string]string, len(changes))
	mergeBase, workingTree := comparison.MergeBase, comparison.OnDisk()
	var blobs map[string]string
	if !workingTree {
		// a version control that cannot name the contents leaves the marks following only the base,
		// not each file's text: still usable, and nothing better can be had from it
		if fingerprinter, found := project.Control.(versioncontrol.Fingerprinter); found {
			blobs, _ = fingerprinter.ContentIDs(stop, repository, comparison.Last())
		}
	}
	for _, change := range changes {
		key := mergeBase + ":"
		switch {
		case change.Status == versioncontrol.Deleted:
			key += "deleted"
		case !workingTree:
			key += blobs[change.Path]
		default:
			content, err := versioncontrol.ReadOnDisk(repository, change.Path)
			if err != nil {
				key += "unreadable"
				break
			}
			sum := sha256.Sum256(content)
			key += hex.EncodeToString(sum[:12])
			if change.Untracked {
				counts[change.Path] = versioncontrol.LineCounts{Added: countLines(content), Binary: isBinary(content)}
			}
		}
		result[change.Path] = key
	}
	return result
}

func countLines(content []byte) int {
	if len(content) == 0 {
		return 0
	}
	lines := bytes.Count(content, []byte{'\n'})
	if content[len(content)-1] != '\n' {
		lines++
	}
	return lines
}

func (project *Project) setChanges(changes []versioncontrol.Change) {
	sort.Slice(changes, func(first, second int) bool { return changes[first].Path < changes[second].Path })
	project.Changes = changes
	project.changeIndex = make(map[string]int, len(changes))
	for index, change := range changes {
		project.changeIndex[change.Path] = index
	}
}

func sortedUnique(paths []string) []string {
	sort.Strings(paths)
	unique := paths[:0]
	for index, path := range paths {
		if index > 0 && path == paths[index-1] {
			continue
		}
		unique = append(unique, path)
	}
	return unique
}
