package fleet

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/failure"
)

// Snapshot is what a project held when a language server started in it, so a file changed after
// it and not saved by the reader is known to be the server's.
type Snapshot struct {
	Server  string
	Files   map[string]bool
	Changed map[string]string // path → hash of its text
}

// TakeSnapshot notes what a project holds before a server starts in it.
func TakeSnapshot(loaded *project.Project, server string) Snapshot {
	snapshot := Snapshot{Server: server, Files: map[string]bool{}, Changed: map[string]string{}}
	for _, path := range loaded.Files {
		snapshot.Files[path] = true
	}
	for path, fingerprint := range loaded.Fingerprints {
		snapshot.Changed[path] = textOf(fingerprint)
	}
	return snapshot
}

// textOf is a fingerprint without its base.
func textOf(fingerprint string) string {
	return fingerprint[strings.LastIndexByte(fingerprint, ':')+1:]
}

// Written records the files language servers wrote, on disk, so they stay the servers' after a restart.
type Written struct {
	path  string
	mutex sync.Mutex
	files map[string]map[string]project.ServerFile // project → file → what wrote it
}

// OpenWritten reads the record from a file; a missing or damaged file starts empty, and an empty
// path keeps nothing on disk.
func OpenWritten(path string) *Written {
	written := &Written{path: path, files: map[string]map[string]project.ServerFile{}}
	if path == "" {
		return written
	}
	if content, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(content, &written.files) // a broken file starts empty: what servers wrote is a hint, kept again on close
	}
	if written.files == nil {
		written.files = map[string]map[string]project.ServerFile{}
	}
	return written
}

// DefaultWrittenPath is the record's file, in the user's configuration folder.
func DefaultWrittenPath() string {
	folder, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(folder, "coddy", "servers-wrote.json")
}

// SortOut moves the files servers wrote out of a project's changes into ServerFiles. Only an
// uncommitted file the reader did not save can be a server's; anything else stays the person's.
func (written *Written) SortOut(loaded *project.Project, snapshot *Snapshot, workingTree bool) error {
	loaded.ServerFiles = nil
	written.mutex.Lock()
	defer written.mutex.Unlock()
	known := written.files[loaded.Path]
	if !workingTree || (snapshot == nil && len(known) == 0) {
		return nil
	}
	onDisk := notCommitted(loaded)
	found := map[string]project.ServerFile{}
	for _, change := range loaded.Changes {
		fingerprint, hashed := loaded.Fingerprints[change.Path]
		if !hashed || change.Status == versioncontrol.Deleted || !onDisk[change.Path] {
			continue // a file gone, or committed, is the person's
		}
		if file, isServers := whoWrote(loaded, change.Path, textOf(fingerprint), known, snapshot); isServers {
			found[change.Path] = file
		}
	}
	loaded.SetAsideServerFiles(found)
	if sameFiles(known, found) {
		return nil
	}
	if len(found) == 0 {
		delete(written.files, loaded.Path)
	} else {
		written.files[loaded.Path] = found
	}
	return written.keep()
}

// notCommitted are the files differing from the last commit; none when unknown, so none is a server's.
func notCommitted(loaded *project.Project) map[string]bool {
	paths := map[string]bool{}
	if loaded.Control == nil {
		return paths
	}
	comparison := versioncontrol.Comparison{MergeBase: versioncontrol.LastCommit, WorkingTree: true}
	changes, err := loaded.Control.Changes(context.Background(), loaded.Path, comparison)
	if err != nil {
		return paths
	}
	for _, change := range changes {
		paths[change.Path] = true
	}
	return paths
}

// whoWrote tells whether a changed file is a server's, and how.
func whoWrote(loaded *project.Project, path, text string, known map[string]project.ServerFile, snapshot *Snapshot) (project.ServerFile, bool) {
	if document.SavedHere(filepath.Join(loaded.Path, filepath.FromSlash(path)), text) {
		return project.ServerFile{}, false
	}
	if file, recorded := known[path]; recorded && (file.Text == text || snapshot != nil) {
		file.Text = text // a server running rewrites its own files
		return file, true
	}
	if snapshot == nil || snapshot.Changed[path] == text {
		return project.ServerFile{}, false
	}
	_, wasChanged := snapshot.Changed[path]
	existed := wasChanged || snapshot.Files[path]
	return project.ServerFile{Path: path, Server: snapshot.Server, Text: text, Existed: existed}, true
}

// sameFiles tells whether two records are equal.
func sameFiles(one, other map[string]project.ServerFile) bool {
	if len(one) != len(other) {
		return false
	}
	for path, file := range one {
		if other[path] != file {
			return false
		}
	}
	return true
}

func (written *Written) keep() error {
	if written.path == "" {
		return nil
	}
	content, err := json.MarshalIndent(written.files, "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(written.path), 0o755)
	}
	if err == nil {
		err = os.WriteFile(written.path, content, 0o644)
	}
	if err != nil {
		return failure.Wrap(RecordNotKept, written.path, err)
	}
	return nil
}

// optionsOf are how each project is read, worked out on the interface's goroutine for a job.
func (fleet *Fleet) optionsOf(projects []string) map[string]project.LoadOptions {
	options := map[string]project.LoadOptions{}
	for _, path := range projects {
		options[path] = fleet.host.LoadOptions(path)
	}
	return options
}

// takeSnapshots reads projects afresh and notes what they hold, before a server starts in them.
func takeSnapshots(server string, options map[string]project.LoadOptions) map[string]*Snapshot {
	snapshots := map[string]*Snapshot{}
	for path, asked := range options {
		snapshot := TakeSnapshot(project.Load(context.Background(), path, asked), server)
		snapshots[path] = &snapshot
	}
	return snapshots
}

// keepSnapshots keeps the first snapshot of each project: a later one would take what a server
// wrote already as the person's.
func (fleet *Fleet) keepSnapshots(snapshots map[string]*Snapshot) {
	for path, snapshot := range snapshots {
		if _, taken := fleet.snapshots[path]; !taken {
			fleet.snapshots[path] = snapshot
		}
	}
}
