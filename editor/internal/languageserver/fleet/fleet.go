// Package fleet runs the language servers of a window: each starts with the first file of its
// language, rests when unasked, and stops with the window.
package fleet

import (
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/datafolder"
	"github.com/akrck02/coddy/editor/internal/machine"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// Models are what the fleet reads of the window, handed to it when it is made as the panes get
// theirs, so the window passes no call through.
type Models struct {
	// Workspace holds the projects, how each is read (to snapshot it before a server writes in
	// it), and whether projects are being read, which servers wait for.
	Workspace *workspace.Workspace
	// InSight tells whether a project is shown, so a server for the whole window reads it.
	InSight func(project *project.Project) bool
	Toast   func(words string)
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
	Import ImportHelp
}

// ImportHelp is the help the servers that import builds get from what knows their build tool and
// model; a part left nil gives none of its help.
type ImportHelp struct {
	// Tool is the build tool's name as people know it ("Gradle"), for the reader to say what it does.
	Tool string
	// Home is a home of its own for the build tool of a server with Import.OwnHome.
	Home   languageserver.Home
	Builds datafolder.Builds
	Parts  datafolder.ModelParts
}

// Fleet is the language servers a window runs, by Key. Its methods run on the interface's
// goroutine; slow work goes to the queue.
type Fleet struct {
	// Rest is how long a server may go unasked before it rests.
	Rest      time.Duration
	FreeSpace func(folder string) (uint64, error)

	models Models
	work   *work.Queue
	wake   func()
	table  []languageserver.Server
	help   ImportHelp
	data   string
	// places are where each server runs or ran, by Key; servers are how each one fares, by name
	places  map[string]*place
	servers map[string]*standing
	version int  // grows with each text told, for every file and server
	stopped bool // the window closed: a server that starts now stops at once
	// written is what servers wrote in the repositories, and what each project held before
	written      *serverfiles.Record
	keys         map[string]string // the Key of the server of each file asked, cached as finding its root reads the disk
	sight        sight
	watchingRest bool
	measuring    bool
	measuredAt   time.Time
	// cannotImport says, by project folder, why an importing server leaves it out; cached
	cannotImport map[string]string
	shown        shownViews
}

// place is one server in one root, by Key, from its start to its stop and its rest.
type place struct {
	name     string
	root     string                 // the folder it reads, "" for one server per window
	client   *languageserver.Client // nil while it does not run
	starting bool
	resting  bool // stopped for going unasked
	// stopping: stopped but not ended; a new one waits, as jdtls saves its workspace in the shared
	// data folder as it stops
	stopping bool
	told     told   // the file it was told last
	restart  string // the set of projects it is started again for; "" for none
	usage    usage  // what it takes, measured while asked
	measured bool
	// released counts the build tool's daemons stopped after its last import, at releasedAt
	released   int
	releasedAt time.Time
	// models are its projects read from a kept model and those imported; they were kept at
	// modelsAt, or not, for modelsErr
	models    datafolder.Models
	modelsAt  time.Time
	modelsErr string
	// lastReading is how long it took to read the projects the time before
	lastReading time.Duration
}

// forget drops what a server that stopped running was told: the next one is told afresh.
func (running *place) forget() {
	running.client, running.told = nil, told{}
}

// standing is how one server, by name, fares: installed or not, failed, crashed, waiting.
type standing struct {
	missing bool // it is not installed
	// installable tells whether its install command can run here
	installable bool
	installing  bool
	// installFailed is why its last install failed, "" when none did
	installFailed string
	failed        string // why it did not start, or kept stopping; "" when it did not
	crashes       int    // how many times it stopped on its own
	waitsOn       string // the server whose import it waits for; "" for none
}

// New is a fleet with no server running yet; wake redraws the window when a server's progress changes.
func New(settings Settings, models Models, queue *work.Queue, wake func()) *Fleet {
	return &Fleet{Rest: DefaultRest, FreeSpace: machine.FreeSpace, models: models, work: queue, wake: wake, table: settings.Table, help: settings.Import,
		data: settings.Data, places: map[string]*place{}, servers: map[string]*standing{},
		written: serverfiles.Open(settings.Wrote),
		keys:    map[string]string{}, sight: sight{adding: map[string]bool{}, projects: map[string][]string{}},
		cannotImport: map[string]string{}}
}

// at is the place of a key, made the first time it is asked for; placeOf names it.
func (fleet *Fleet) at(key string) *place {
	found := fleet.places[key]
	if found == nil {
		found = &place{}
		fleet.places[key] = found
	}
	return found
}

// placeOf is the place of a server in a root, given their names. A key is never split back into
// them, as a server's name and a root may both hold spaces.
func (fleet *Fleet) placeOf(server languageserver.Server, root string) *place {
	found := fleet.at(Key(server, root))
	found.name, found.root = server.Name, root
	return found
}

// standingOf is how a server, by name, fares, made the first time it is asked for.
func (fleet *Fleet) standingOf(name string) *standing {
	found := fleet.servers[name]
	if found == nil {
		found = &standing{}
		fleet.servers[name] = found
	}
	return found
}

// runningPlaces are the places whose server runs, sorted by key, so of one server's clients
// (one per project) the same one comes first each time.
func (fleet *Fleet) runningPlaces() []*place {
	var running []*place // none most of the time: then nothing is made, each frame
	for _, key := range slices.Sorted(maps.Keys(fleet.places)) {
		if fleet.places[key].client != nil {
			running = append(running, fleet.places[key])
		}
	}
	return running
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
func (fleet *Fleet) Running(key string) *languageserver.Client { return fleet.at(key).client }

// RunningCount is how many servers run.
func (fleet *Fleet) RunningCount() int {
	count := 0
	for _, each := range fleet.places {
		if each.client != nil {
			count++
		}
	}
	return count
}

// Starting tells whether the server of a key is starting.
func (fleet *Fleet) Starting(key string) bool { return fleet.at(key).starting }

// Missing tells whether a server, by name, is not installed.
func (fleet *Fleet) Missing(name string) bool { return fleet.standingOf(name).missing }

// Failed says why a server, by name, did not start or was left stopped; "" when it was not.
func (fleet *Fleet) Failed(name string) string { return fleet.standingOf(name).failed }

// Crashes is how many times a server, by name, stopped on its own.
func (fleet *Fleet) Crashes(name string) int { return fleet.standingOf(name).crashes }

// Written is what servers wrote in the repositories, kept across starts of the reader.
func (fleet *Fleet) Written() *serverfiles.Record { return fleet.written }

// CannotImport says why the servers that import builds leave a project out; "" when they do not.
func (fleet *Fleet) CannotImport(project string) string { return fleet.cannotImport[project] }

// ProjectsChanged forgets what is worked out from the projects, as a go.mod may have come or gone.
func (fleet *Fleet) ProjectsChanged() {
	clear(fleet.keys)
	clear(fleet.sight.projects)
}

// Stop stops every server, together, and waits for them.
func (fleet *Fleet) Stop() {
	fleet.stopped = true
	var waiting sync.WaitGroup
	for _, running := range fleet.runningPlaces() {
		client := running.client
		waiting.Add(1)
		go func() {
			defer waiting.Done()
			client.Stop()
		}()
		running.client = nil
	}
	waiting.Wait()
	fleet.touched()
}

// loading tells whether projects are being read: a server for the whole window would miss them.
func (fleet *Fleet) loading() bool { return fleet.models.Workspace.Reading() > 0 }
