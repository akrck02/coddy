package window

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/watch"
)

// watching keeps the projects' folders watched, so a change on disk reads its project again.
// Everything but the watcher's own goroutines lives on the interface's goroutine.
type watching struct {
	watcher watch.Watcher // nil watches nothing
	// folders are the tree folders watched of each project, by its path; a map is replaced, never changed
	folders map[string]map[string]bool
	// heard are the folders batches named in each project since it was last read, by its path
	heard map[string][]string
	// reading is when the reading under way of each project began, by its path
	reading map[string]time.Time
	// held are the batches that wait for a project's reading under way, which began before them
	held map[string]watch.Batch

	// wanted is the last list of folders asked for; signal wakes the goroutine that watches them
	lock   sync.Mutex
	wanted []string
	signal chan struct{}
}

// watchedProject is what whatChanged knows of a project.
type watchedProject struct {
	folders      map[string]bool // its tree's folders watched
	stateFolders []string
	readFrom     time.Time // when its latest reading began, ended or not
	reading      bool      // a reading is under way
	stateStamp   string    // the state its last reading left, "" for unknown
}

// whatChanged tells which projects a batch reads again, and which wait for their reading under
// way. A project is left alone when the batch names none of its folders, when it began reading
// after the batch's last change, or when only its state folders changed and their stamp, as
// stampNow reads it, is still the one its last reading left: its own reads wrote them.
func whatChanged(projects []watchedProject, batch watch.Batch, stampNow func(index int) string) (refresh, wait []int) {
	for index, watched := range projects {
		inTree, inState := false, false
		for _, folder := range batch.Folders {
			inTree = inTree || watched.folders[folder]
			inState = inState || slices.Contains(watched.stateFolders, folder)
		}
		switch {
		case !inTree && !inState, watched.readFrom.After(batch.Last):
			continue
		case watched.reading:
			wait = append(wait, index)
		case !inTree && watched.stateStamp != "" && stampNow(index) == watched.stateStamp:
			continue
		default:
			refresh = append(refresh, index)
		}
	}
	return refresh, wait
}

// listen starts hearing the watcher's batches, and watching the folders asked for.
func (opened *projects) listen() {
	watched := &opened.watching
	watched.folders, watched.heard = map[string]map[string]bool{}, map[string][]string{}
	watched.reading, watched.held = map[string]time.Time{}, map[string]watch.Batch{}
	watched.signal = make(chan struct{}, 1)
	go func() {
		for batch := range watched.watcher.Changed() {
			opened.work.Post(func() { opened.changedOnDisk(batch) })
		}
	}()
	go func() {
		for range watched.signal {
			watched.lock.Lock()
			folders := watched.wanted
			watched.lock.Unlock()
			if err := watched.watcher.Watch(folders); err != nil {
				opened.work.Post(func() { opened.toast.Say("Changes on disk may go unheard: " + err.Error()) })
			}
		}
	}()
}

// stopWatching stops the watcher and what hears it.
func (opened *projects) stopWatching() {
	if opened.watching.watcher == nil {
		return
	}
	// a watcher that fails to close has nothing left to tell: the window is gone
	_ = opened.watching.watcher.Close()
	close(opened.watching.signal)
}

// changedOnDisk reads again the projects a batch changed, off the interface's goroutine as reading
// their state stamps is reading the disk.
func (opened *projects) changedOnDisk(batch watch.Batch) {
	projects := slices.Clone(opened.workspace.Projects)
	watched := make([]watchedProject, len(projects))
	for index, read := range projects {
		watched[index] = opened.watchedProject(read)
		opened.noteHeard(read, batch.Folders)
	}
	opened.work.Run("", func(context.Context) func() {
		refresh, wait := whatChanged(watched, batch, func(index int) string { return stampNow(projects[index]) })
		return func() {
			for _, index := range wait {
				opened.hold(projects[index].Path, batch)
			}
			for _, index := range refresh {
				if now := opened.workspace.ProjectIndex(projects[index].Path); now >= 0 {
					opened.refresh(now)
				}
			}
		}
	})
}

// watchedProject is what whatChanged needs of a project, as it is now.
func (opened *projects) watchedProject(read *project.Project) watchedProject {
	watched := watchedProject{folders: opened.watching.folders[read.Path], stateFolders: read.StateFolders,
		readFrom: read.ReadFrom, stateStamp: read.StateStamp}
	if began, found := opened.watching.reading[read.Path]; found {
		watched.readFrom, watched.reading = began, true
	}
	return watched
}

// stampNow is the state a project's folders hold now; "" without a version control that stamps it.
func stampNow(read *project.Project) string {
	stamper, found := read.Control.(versioncontrol.StateStamper)
	if !found {
		return ""
	}
	stamp, _ := stamper.StateStamp(read.StateFolders)
	return stamp
}

// noteHeard keeps the folders a batch named inside a project, but for its state's, so its next
// reading looks in them for new folders to watch.
func (opened *projects) noteHeard(read *project.Project, folders []string) {
	for _, folder := range folders {
		if inside(read.Path, folder) && !slices.Contains(read.StateFolders, folder) {
			opened.watching.heard[read.Path] = append(opened.watching.heard[read.Path], folder)
		}
	}
}

// hold keeps a batch for a project until its reading under way arrives, merged with any kept;
// once arrived already, it hears the batch again.
func (opened *projects) hold(path string, batch watch.Batch) {
	if _, reading := opened.watching.reading[path]; !reading {
		opened.changedOnDisk(batch)
		return
	}
	kept, found := opened.watching.held[path]
	if found {
		batch.Folders = append(slices.Clone(kept.Folders), batch.Folders...)
		batch.Last = later(kept.Last, batch.Last)
	}
	opened.watching.held[path] = batch
}

// began notes that a project's reading began now, and gives what its reading looks in for the
// folders to keep watching: the ones watched, and those heard since.
func (opened *projects) began(path string) (watched map[string]bool, heard []string) {
	if opened.watching.watcher == nil {
		return nil, nil
	}
	opened.watching.reading[path] = time.Now()
	return opened.watching.folders[path], slices.Clone(opened.watching.heard[path])
}

// arrived watches a project's folders once its reading arrived, forgets the folders heard it
// looked in, and hears the batch held for it.
func (opened *projects) arrived(loaded *project.Project, folders map[string]bool, looked int) {
	if opened.watching.watcher == nil {
		return
	}
	delete(opened.watching.reading, loaded.Path)
	opened.watching.heard[loaded.Path] = opened.watching.heard[loaded.Path][looked:]
	opened.watching.folders[loaded.Path] = folders
	opened.watchAll()
	if held, found := opened.watching.held[loaded.Path]; found {
		delete(opened.watching.held, loaded.Path)
		opened.changedOnDisk(held)
	}
}

// watchAll asks the watcher for every project's folders: its tree's and its state's.
func (opened *projects) watchAll() {
	var folders []string
	for _, read := range opened.workspace.Projects {
		folders = append(append(folders, slices.Collect(maps.Keys(opened.watching.folders[read.Path]))...), read.StateFolders...)
	}
	slices.Sort(folders)
	watched := &opened.watching
	watched.lock.Lock()
	watched.wanted = slices.Compact(folders)
	watched.lock.Unlock()
	select {
	case watched.signal <- struct{}{}:
	default: // the goroutine is already woken, and reads the latest list
	}
}

// watchedFolders are the tree folders to watch of a project read: every folder holding a listed
// file and each one above it up to the root, as a folder holding only folders hears a new one
// made in it; and the folders not listed that hold no file, as a folder made empty lists
// nothing yet: those watched before, and those inside the folders heard. A folder holding a
// file not listed is ignored, as a build's output.
func watchedFolders(read *project.Project, before map[string]bool, heard []string) map[string]bool {
	folders := map[string]bool{read.Path: true}
	for _, file := range read.Files {
		for folder := filepath.Dir(filepath.Join(read.Path, filepath.FromSlash(file))); !folders[folder]; folder = filepath.Dir(folder) {
			folders[folder] = true
		}
	}
	for folder := range before {
		if !folders[folder] {
			addEmptyFolders(folders, folder)
		}
	}
	for _, folder := range heard {
		if inside(read.Path, folder) && !slices.Contains(read.StateFolders, folder) {
			addEmptyFolders(folders, folder)
		}
	}
	return folders
}

// addEmptyFolders adds a folder that holds no file, unless it is listed, then looks the same way
// into each folder inside it not listed. A folder holding a file not listed is left out whole.
func addEmptyFolders(folders map[string]bool, folder string) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return // gone since: the folder above it tells
	}
	if !folders[folder] {
		for _, entry := range entries {
			if !entry.IsDir() {
				return
			}
		}
		folders[folder] = true
	}
	for _, entry := range entries {
		if inner := filepath.Join(folder, entry.Name()); entry.IsDir() && !folders[inner] {
			addEmptyFolders(folders, inner)
		}
	}
}

// inside tells whether a folder is a root or inside it.
func inside(root, folder string) bool {
	return folder == root || strings.HasPrefix(folder, root+string(filepath.Separator))
}

// later is the later of two times.
func later(one, other time.Time) time.Time {
	if other.After(one) {
		return other
	}
	return one
}
