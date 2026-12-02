// Package serverfiles tells the files a language server wrote in a project apart from the
// person's changes: a snapshot of the project before the server starts, and a record on disk of
// what servers wrote, so they stay the servers' after a restart.
package serverfiles

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/akrck02/coddy/editor/internal/configuration"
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

// Take notes what a project holds before a server starts in it.
func Take(loaded *project.Project, server string) Snapshot {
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

// Record keeps the files language servers wrote, on disk, so they stay the servers' after a
// restart, and what each project held before a server first started in it.
type Record struct {
	path  string
	mutex sync.Mutex
	files map[string]map[string]project.ServerFile // project → file → what wrote it
	// snapshots are what each project held when a server first started in it, by its path; they
	// are not kept on disk, as the record is
	snapshots map[string]*Snapshot
}

// Open reads the record from a file; a missing or damaged file starts empty, and an empty
// path keeps nothing on disk.
func Open(path string) *Record {
	written := &Record{path: path, files: map[string]map[string]project.ServerFile{}, snapshots: map[string]*Snapshot{}}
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

// DefaultPath is the record's file, in the user's configuration folder.
func DefaultPath() string {
	return configuration.Path("servers-wrote.json")
}

// TakeEach reads projects afresh, each as its options say, and notes what they hold before a
// server starts in them, by project path.
func TakeEach(server string, options map[string]project.LoadOptions) map[string]*Snapshot {
	snapshots := map[string]*Snapshot{}
	for path, asked := range options {
		snapshot := Take(project.Load(context.Background(), path, asked), server)
		snapshots[path] = &snapshot
	}
	return snapshots
}

// KeepSnapshots keeps what each project held before a server started in it, unless it has one
// already: a later one would take what a server wrote already as the person's.
func (written *Record) KeepSnapshots(snapshots map[string]*Snapshot) {
	written.mutex.Lock()
	defer written.mutex.Unlock()
	for path, snapshot := range snapshots {
		if _, taken := written.snapshots[path]; !taken {
			written.snapshots[path] = snapshot
		}
	}
}

// Snapshot is what a project held when a server first started in it, nil when none has.
func (written *Record) Snapshot(path string) *Snapshot {
	written.mutex.Lock()
	defer written.mutex.Unlock()
	return written.snapshots[path]
}

// SortOut moves the files servers wrote out of a project's changes into ServerFiles, against
// what it held before a server first started in it. Only an uncommitted file the reader did not
// save can be a server's; anything else stays the person's.
func (written *Record) SortOut(loaded *project.Project, workingTree bool) error {
	loaded.ServerFiles = nil
	written.mutex.Lock()
	defer written.mutex.Unlock()
	snapshot := written.snapshots[loaded.Path]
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

func (written *Record) keep() error {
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
