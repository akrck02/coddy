// Package watch tells which folders changed on disk, one quiet burst at a time, so what was read
// from them can be read again.
//
// It watches folders, not trees: each folder given is watched without its subfolders, so the
// caller chooses which ones matter (those holding a file it lists) and leaves the rest, such as
// a build's output, unheard. A burst of changes, like a checkout of thousands of files, becomes
// one Batch once the disk is quiet.
package watch

import (
	"slices"
	"time"
)

// Batch is the folders where an entry was added, removed or written, up to Last: the time of the
// latest change heard. Whatever began reading after Last has seen these changes already.
type Batch struct {
	Folders []string
	Last    time.Time
}

// Watcher tells which folders changed on disk, once a burst of changes is quiet.
type Watcher interface {
	// Watch watches these folders, each without its subfolders, and forgets the others.
	Watch(folders []string) error
	// Changed gives the batches; it is closed by Close.
	Changed() <-chan Batch
	// Close stops watching.
	Close() error
}

// quietTime is how long the disk must be quiet before a burst is told.
const quietTime = 200 * time.Millisecond

// batchGap is the least time between two batches, so a disk that never goes quiet, like a
// build writing beside the sources, is told once a second.
const batchGap = time.Second

// burst gathers the folders changed until they are told.
type burst struct {
	folders []string
	first   time.Time // the first change not yet told
	last    time.Time // the latest change not yet told
	toldAt  time.Time // when the last batch was told
}

// add notes a change in a folder, heard at now; changes may be added out of order.
func (gathered *burst) add(folder string, now time.Time) {
	if len(gathered.folders) == 0 || now.Before(gathered.first) {
		gathered.first = now
	}
	if now.After(gathered.last) || len(gathered.folders) == 0 {
		gathered.last = now
	}
	if !slices.Contains(gathered.folders, folder) {
		gathered.folders = append(gathered.folders, folder)
	}
}

// due tells whether the changes gathered are to be told at now: the disk has been quiet for
// quietTime, or busy since batchGap; never sooner than batchGap after the last batch.
func (gathered *burst) due(now time.Time) bool {
	if len(gathered.folders) == 0 || now.Sub(gathered.toldAt) < batchGap {
		return false
	}
	return now.Sub(gathered.last) >= quietTime || now.Sub(gathered.first) >= batchGap
}

// take gives the changes gathered as a batch told at now, and starts gathering again.
func (gathered *burst) take(now time.Time) Batch {
	batch := Batch{Folders: gathered.folders, Last: gathered.last}
	gathered.folders, gathered.toldAt = nil, now
	return batch
}
