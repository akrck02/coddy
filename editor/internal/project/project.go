// Package project is one project as Coddy reads it: its branch, its base, its changes and its
// files. It knows nothing about the screen.
package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/failure"
)

// Project is one repository of the development.
type Project struct {
	Name string
	Path string

	Branch string
	// Base is the ref compared against (origin/main, a tag, a commit); MergeBase is where the branch left it.
	Base      string
	MergeBase string
	Ahead     int // commits on the branch since it left the base
	// Head, when set, is a commit read instead of the disk: a pull request's, not checked out.
	Head string

	Changes []versioncontrol.Change // sorted by path
	Files   []string                // every file, sorted
	// Counts are the lines each changed file adds and removes, by its current path.
	Counts map[string]versioncontrol.LineCounts
	// Fingerprints name each changed file's text, so a reviewed file shows again when it changes.
	Fingerprints map[string]string
	// ServerFiles are the files language servers wrote, left out of Changes (SortOut)
	ServerFiles []ServerFile

	changeIndex map[string]int

	Control versioncontrol.VersionControl
	// Root is the plain folder this project was found in, when that folder shows it in its tree; "" otherwise.
	Root string

	Loaded bool
	// ReadFrom is when this reading began: a change on disk made before it is already in it.
	ReadFrom time.Time
	// StateFolders hold the version control's state (StateStamper); nil without it.
	StateFolders []string
	// StateStamp is the state its folders held once this reading's last call that may write
	// them ended; "" without it, or when something else wrote them since.
	StateStamp string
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
	// Base, when set, replaces the project's default branch as the ref compared against.
	Base string
	// WorkingTree counts the changes not committed yet.
	WorkingTree bool
	// Control reads the project; without one it is not read (NoVersionControl).
	Control versioncontrol.VersionControl
	// Head, when set, is a pull request's commit compared instead of the disk.
	Head string
}

// LoadProject reads a project's branch, base, changes and files. Cancelling stop leaves it
// incomplete; optional powers the version control lacks (History, Counter) are done without.
func Load(stop context.Context, path string, options LoadOptions) *Project {
	project := &Project{Name: filepath.Base(path), Path: path, Control: options.Control, Head: options.Head, Loaded: true, ReadFrom: time.Now()}
	control := options.Control
	if control == nil {
		project.Error = NoVersionControl
		return project
	}
	if stamper, found := control.(versioncontrol.StateStamper); found {
		project.StateFolders = stamper.StateFolders(path)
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
	// deleted files stay in the tree, to read what was removed
	for _, change := range changes {
		files = append(files, change.Path)
	}
	project.Files = sortedUnique(files)
	return project
}

// chooseBase is the base asked for if known (BaseNotFound if not), else the default base.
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

// mergeBase is where the development left its base; the base itself without a history.
func mergeBase(control versioncontrol.VersionControl, path, head, base string) (string, error) {
	if history, found := control.(versioncontrol.History); found {
		return history.MergeBase(path, head, base)
	}
	return base, nil
}

// loadChanges keeps in the project its commits ahead, changes, counts and fingerprints.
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
	project.stampState(time.Now())
	if project.Counts == nil {
		project.Counts = map[string]versioncontrol.LineCounts{}
	}
	project.Fingerprints = fingerprints(stop, project, comparison, changes)
	return changes
}

// stampState keeps the state's stamp once the reads that may rewrite it ended at written. A state
// written after that is another program's, so the stamp is left empty and a change to the
// state reads the project again.
func (project *Project) stampState(written time.Time) {
	stamper, found := project.Control.(versioncontrol.StateStamper)
	if !found || project.StateFolders == nil {
		return
	}
	project.StateStamp = ""
	if stamp, newest := stamper.StateStamp(project.StateFolders); !newest.After(written) {
		project.StateStamp = stamp
	}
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

// fingerprints names each changed file's text, prefixed by the base so another base restarts the
// review. It also counts untracked files' lines, as wholly added.
func fingerprints(stop context.Context, project *Project, comparison versioncontrol.Comparison, changes []versioncontrol.Change) map[string]string {
	repository, counts := project.Path, project.Counts
	result := make(map[string]string, len(changes))
	mergeBase, workingTree := comparison.MergeBase, comparison.OnDisk()
	var blobs map[string]string
	if !workingTree {
		// without content ids, marks follow only the base: still usable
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
				counts[change.Path] = versioncontrol.LineCounts{Added: countLines(content), Binary: versioncontrol.IsBinary(content)}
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

// sortedUnique sorts paths and drops those twice, in place.
func sortedUnique(paths []string) []string {
	slices.Sort(paths)
	return slices.Compact(paths)
}

// ServerFile is a file a language server wrote in a project.
type ServerFile struct {
	Path   string
	Server string
	Text   string // the hash of its text when it was found
	// Existed: the file was there before the server started, so it may be the person's.
	Existed bool `json:",omitempty"`
}

// SetAsideServerFiles moves the files a language server wrote out of Changes into ServerFiles.
func (project *Project) SetAsideServerFiles(found map[string]ServerFile) {
	if len(found) == 0 {
		return
	}
	kept := make([]versioncontrol.Change, 0, len(project.Changes))
	for _, change := range project.Changes {
		if file, isServers := found[change.Path]; isServers {
			project.ServerFiles = append(project.ServerFiles, file)
			delete(project.Counts, change.Path)
			delete(project.Fingerprints, change.Path)
			continue
		}
		kept = append(kept, change)
	}
	project.setChanges(kept)
	sort.Slice(project.ServerFiles, func(first, second int) bool {
		return project.ServerFiles[first].Path < project.ServerFiles[second].Path
	})
}
