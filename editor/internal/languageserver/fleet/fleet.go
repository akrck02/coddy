// Package fleet runs the language servers of a window: each starts with the first file of its
// language, rests when unasked, and stops with the window.
package fleet

import (
	"slices"
	"sync"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/work"
)

// Host is what the servers need of the window that runs them.
type Host interface {
	// Loading tells whether projects are being read; servers wait for them.
	Loading() bool
	Projects() []*project.Project
	// InSight tells whether a project is shown, so a server for the whole window reads it.
	InSight(project *project.Project) bool
	// LoadOptions are how a project is read, to snapshot it before a server writes in it.
	LoadOptions(path string) project.LoadOptions
	Toast(words string)
}

// Settings are how a Fleet runs its servers.
type Settings struct {
	// Table is the servers of the plugins on.
	Table []languageserver.Server
	// Wrote is the file that keeps what servers wrote in the repositories.
	Wrote string
	// Data is the folder the servers keep their indexes in, one folder each; "" is the reader's own.
	Data string
	// Import helps the servers that import their projects' builds; left empty, it gives none.
	Import languageserver.ImportHelp
}

// Fleet is the language servers a window runs, by Key. Its methods run on the interface's
// goroutine; slow work goes to the queue.
type Fleet struct {
	// Rest is how long a server may go unasked before it rests.
	Rest      time.Duration
	FreeSpace func(folder string) (uint64, error)

	host     Host
	work     *work.Queue
	wake     func()
	table    []languageserver.Server
	data     string
	running  map[string]*languageserver.Client
	starting map[string]bool
	told     map[string]told // the file each server was told last, by key
	version  int             // grows with each text told, for every file and server
	missing  map[string]bool // servers not installed, by name
	// installable: missing servers whose install command can run here, by name
	installable   map[string]bool
	installing    map[string]bool
	installFailed map[string]string
	failed        map[string]string // why each server did not start, or kept stopping, by name
	crashes       map[string]int    // how many times each server stopped on its own
	stopped       bool              // the window closed: a server that starts now stops at once
	// snapshots are what each project held when a server started in it, by folder
	snapshots map[string]*Snapshot
	written   *Written
	adding    map[string]bool   // projects being added to a server for the whole window
	roots     map[string]string // the root of each file asked, cached as finding it reads the disk
	// openProject is the project folder of the open file, as the last Serve was told
	openProject string
	// inSight are, by server name, the projects in sight with a file it reads; restarting is the
	// set a server is started again for, by key
	inSight    map[string][]string
	restarting map[string]string
	// resting are the servers stopped for going unasked, by key with their name
	resting      map[string]string
	watchingRest bool
	// usage is what each running server takes, by key, measured while asked
	usage      map[string]usage
	measuring  bool
	measuredAt time.Time
	// queued are the servers waiting for another's import, by name, with the other's
	queued map[string]string
	// stopping are the servers stopped but not ended, by key: a new one waits, as jdtls saves its
	// workspace in the shared data folder as it stops
	stopping map[string]bool
	// cannotImport says, by project folder, why an importing server leaves it out; cached
	cannotImport map[string]string
	// revision grows each time a map the views are made from changes (touched)
	revision int
	shown    shownViews
}

// New is a fleet with no server running yet; wake redraws the window when a server's progress changes.
func New(settings Settings, host Host, queue *work.Queue, wake func()) *Fleet {
	return &Fleet{Rest: DefaultRest, FreeSpace: languageserver.FreeSpace, host: host, work: queue, wake: wake, table: helped(settings.Table, settings.Import),
		data: settings.Data, running: map[string]*languageserver.Client{}, starting: map[string]bool{}, told: map[string]told{},
		missing: map[string]bool{}, installable: map[string]bool{}, installing: map[string]bool{},
		installFailed: map[string]string{}, failed: map[string]string{}, crashes: map[string]int{},
		snapshots: map[string]*Snapshot{}, written: OpenWritten(settings.Wrote),
		adding: map[string]bool{}, roots: map[string]string{}, inSight: map[string][]string{},
		restarting: map[string]string{}, resting: map[string]string{}, usage: map[string]usage{},
		queued: map[string]string{}, stopping: map[string]bool{}, cannotImport: map[string]string{}}
}

// helped is the table with the import help given to each server that imports builds.
func helped(table []languageserver.Server, help languageserver.ImportHelp) []languageserver.Server {
	given := slices.Clone(table)
	for index := range given {
		if given[index].Import.OwnHome || given[index].Import.Models != nil {
			given[index].Import.Help = help
		}
	}
	return given
}

// Key names a server running in a root ("" for one per window).
func Key(server languageserver.Server, root string) string {
	if root == "" {
		return server.Name
	}
	return server.Name + " " + root
}

// Named is the server of a name in the fleet's table.
func (fleet *Fleet) Named(name string) (languageserver.Server, bool) {
	for _, server := range fleet.table {
		if server.Name == name {
			return server, true
		}
	}
	return languageserver.Server{}, false
}

// Reads tells whether a server of the table reads a language, by the protocol's name of it.
func (fleet *Fleet) Reads(language string) bool {
	_, found := languageserver.ServerFor(fleet.table, language)
	return found
}

// Running is the server running for a key, nil for none.
func (fleet *Fleet) Running(key string) *languageserver.Client { return fleet.running[key] }

// RunningCount is how many servers run.
func (fleet *Fleet) RunningCount() int { return len(fleet.running) }

// Starting tells whether the server of a key is starting.
func (fleet *Fleet) Starting(key string) bool { return fleet.starting[key] }

// Missing tells whether a server, by name, is not installed.
func (fleet *Fleet) Missing(name string) bool { return fleet.missing[name] }

// Failed says why a server, by name, did not start or was left stopped; "" when it was not.
func (fleet *Fleet) Failed(name string) string { return fleet.failed[name] }

// Crashes is how many times a server, by name, stopped on its own.
func (fleet *Fleet) Crashes(name string) int { return fleet.crashes[name] }

// Snapshot is what a project held when a server first started in it, nil when none has.
func (fleet *Fleet) Snapshot(project string) *Snapshot { return fleet.snapshots[project] }

// Written is what servers wrote in the repositories, kept across starts of the reader.
func (fleet *Fleet) Written() *Written { return fleet.written }

// CannotImport says why the servers that import builds leave a project out; "" when they do not.
func (fleet *Fleet) CannotImport(project string) string { return fleet.cannotImport[project] }

// ProjectsChanged forgets what is worked out from the projects, as a go.mod may have come or gone.
func (fleet *Fleet) ProjectsChanged() {
	clear(fleet.roots)
	clear(fleet.inSight)
}

// Stop stops every server, together, and waits for them.
func (fleet *Fleet) Stop() {
	fleet.stopped = true
	var waiting sync.WaitGroup
	for _, client := range fleet.running {
		waiting.Add(1)
		go func() {
			defer waiting.Done()
			client.Stop()
		}()
	}
	waiting.Wait()
	fleet.running = map[string]*languageserver.Client{}
	fleet.touched()
}
