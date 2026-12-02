package fleet

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/format/english"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
)

// State is where a language server stands.
type State int

const (
	// Ready servers answer at once.
	Ready State = iota
	// Working servers read the projects: they answer, maybe not with everything.
	Working
	// Starting servers start, or wait for another to import first.
	Starting
	// Resting servers were stopped for going unasked; a question starts them again.
	Resting
	// Broken servers are not installed, or did not start.
	Broken
)

// View is one language server as a person is shown it.
type View struct {
	Key, Name   string
	Client      *languageserver.Client // nil while it does not run
	State       State
	Headline    string  // "Importing · 12 of 32 projects", "Ready", "Not installed"
	Fraction    float32 // how far, from 0 to 1; -1 when it cannot be told
	Progress    languageserver.Progress
	Why         string // why it does not run, for one that does not
	Installable bool   // missing, and its installer can run here
	LeftOut     []LeftOutProject
	// LastReading is how long a running server took to read the projects the time before; 0 when unknown
	LastReading time.Duration
	// FromModel of its projects were read from their kept model and Imported imported; the models
	// were last kept at ModelsKeptAt, or not, for ModelsWhy
	FromModel, Imported int
	ModelsKeptAt        time.Time
	ModelsWhy           string
	// BuildTool names, for a server that imports builds, the tool it imports with ("Gradle")
	BuildTool string
	// Usage is what it takes, "memory 1.2 GB · index 4.1 GB", while the panel measures it; "" until then
	Usage string
	// Daemons are how many daemons of its build tool's own home ran when last measured
	Daemons int
	// Released are how many daemons the reader stopped after its last import, at ReleasedAt
	Released   int
	ReleasedAt time.Time
}

// LeftOutProject is a project a server does not read, and why.
type LeftOutProject struct{ Name, Why string }

// shownViews are the views made last and what they were made from, so an unchanged frame makes nothing.
type shownViews struct {
	made     bool   // false once what they are made from changed (touched)
	versions uint64 // the running servers' versions, added up: each only grows
	second   int64  // the second the views were made in, while a server is at work; else 0
	projects []*project.Project
	views    []View
}

// Views are every server the fleet knows of, sorted by name, remade only when something changes.
// The slice is kept, so callers must not change it.
func (fleet *Fleet) Views() []View {
	shown := &fleet.shown
	var versions uint64 // the running servers' versions added up: as each only grows, the sum changes with any
	for _, each := range fleet.places {
		if each.client != nil {
			versions += each.client.ProgressVersion()
		}
	}
	second, projects := shown.workingSecond(), fleet.models.Workspace.Projects
	if shown.made && shown.versions == versions && shown.second == second &&
		slices.Equal(shown.projects, projects) {
		return shown.views
	}
	shown.views = fleet.makeViews()
	before := shown.second
	shown.made, shown.versions, shown.second = true, versions, shown.workingSecond()
	shown.projects = append(shown.projects[:0], projects...)
	if shown.second != 0 && shown.second != before {
		wakeAtNextSecond(fleet.wake) // once a second: a remake within it has a frame coming already
	}
	return shown.views
}

// wakeAtNextSecond calls wake as the next second starts, so the clock of a server at work moves.
func wakeAtNextSecond(wake func()) {
	now := time.Now()
	time.AfterFunc(now.Truncate(time.Second).Add(time.Second).Sub(now), wake)
}

// touched tells the views that what they are made from changed, so the next frame makes them again.
func (fleet *Fleet) touched() { fleet.shown.made = false }

// workingSecond is the current second while a shown server is at work, as its clock moves; else 0.
func (shown *shownViews) workingSecond() int64 {
	for _, view := range shown.views {
		if view.Client != nil && (view.State == Working || view.State == Starting) {
			return time.Now().Unix()
		}
	}
	return 0
}

func (fleet *Fleet) makeViews() []View {
	var views []View // none most of the time: then nothing is made, each frame
	add := func(view View) {
		for _, known := range views {
			if known.Name == view.Name {
				return // a few servers at most: cheaper than a map
			}
		}
		views = append(views, view)
	}
	keys := slices.Sorted(maps.Keys(fleet.places)) // so of one server's clients the same one is shown each time
	for _, key := range keys {
		if each := fleet.places[key]; each.client != nil {
			add(fleet.runningView(key, each))
		}
	}
	for _, key := range keys {
		if each := fleet.places[key]; each.starting {
			add(View{Key: key, Name: each.name, State: Starting, Headline: "Starting", Fraction: -1})
		}
	}
	fleet.addStoppedViews(add)
	sort.SliceStable(views, func(first, second int) bool { return views[first].Name < views[second].Name })
	return views
}

// runningView is a running server with what the fleet knows of it: the projects it leaves out,
// how it read their models, what it takes and the daemons stopped after its imports.
func (fleet *Fleet) runningView(key string, each *place) View {
	client := each.client
	view := runningViewOf(client)
	view.Key, view.LeftOut, view.LastReading = key, fleet.Imports.leftOut(client.Server, fleet.models.Workspace.Projects), each.lastReading
	if imports := client.Server.Import; imports.OwnHome || imports.Models != nil {
		view.BuildTool = fleet.help.Tool
	}
	view.FromModel, view.Imported = len(each.models.StandIns), len(each.models.ToImport)
	view.ModelsKeptAt, view.ModelsWhy = each.modelsAt, each.modelsErr
	view.Daemons, view.Released, view.ReleasedAt = each.usage.daemons, each.released, each.releasedAt
	if each.measured {
		view.Usage = each.usage.text()
	}
	return view
}

// addStoppedViews adds the servers that do not run: resting, waiting for another, not installed,
// or failed.
func (fleet *Fleet) addStoppedViews(add func(View)) {
	for _, each := range fleet.places {
		if each.resting {
			add(View{Name: each.name, State: Resting, Headline: "Resting", Fraction: -1,
				Why: "Stopped while nobody asks it anything: following a name or asking its uses starts it again."})
		}
	}
	for name, server := range fleet.servers {
		switch {
		case server.waitsOn != "":
			add(View{Name: name, State: Starting, Headline: "Waits for " + server.waitsOn, Fraction: -1,
				Why: "It starts once " + server.waitsOn + " has imported the projects, so the two do not import at once."})
		case server.missing:
			declared, _ := fleet.Named(name)
			add(server.view(name, declared.Install))
		case server.failed != "":
			add(View{Name: name, State: Broken, Headline: "Did not start", Fraction: -1, Why: server.failed})
		}
	}
}

// view is a server not installed: being installed, or how to install it with its command.
func (missing *standing) view(name, install string) View {
	if missing.installing {
		return View{Name: name, State: Starting, Headline: "Installing", Fraction: -1,
			Why: "Running " + install + "…"}
	}
	view := View{Name: name, State: Broken, Headline: "Not installed", Fraction: -1,
		Why: "Install it with: " + install, Installable: missing.installable}
	if why := missing.installFailed; why != "" {
		view.Headline, view.Why = "Install failed", why
	}
	return view
}

// ViewOfClient is the view of a server the fleet runs, with what the fleet knows of it, such as how
// long it read the projects the time before; false for nil or a client it does not run.
func (fleet *Fleet) ViewOfClient(client *languageserver.Client) (View, bool) {
	if client == nil {
		return View{}, false
	}
	for _, view := range fleet.Views() {
		if view.Client == client {
			return view, true
		}
	}
	return View{}, false
}

// runningViewOf is a running server by what it says of itself: ready, or what it works on and how
// far it is.
func runningViewOf(client *languageserver.Client) View {
	view := ViewOf(client.Progress())
	view.Name, view.Client = client.Server.Name, client
	return view
}

// ViewOf is where a server stands by what it says of itself.
func ViewOf(progress languageserver.Progress) View {
	view := View{Progress: progress, Fraction: -1}
	if progress.Phase == "ready" {
		view.State, view.Headline, view.Fraction = Ready, "Ready", 1
		return view
	}
	view.State, view.Headline = Working, english.Capitalised(progress.Phase)
	if progress.Phase == "starting" {
		view.State = Starting
	}
	done, total := ProjectsDone(progress)
	switch {
	case progress.Percent >= 0:
		view.Fraction = float32(progress.Percent) / 100
		view.Headline += " · " + strconv.Itoa(progress.Percent) + " %"
	case total > 1: // one project, still being read, is not 100 %
		view.Fraction = float32(done) / float32(total)
	}
	if total > 1 {
		view.Headline += fmt.Sprintf(" · %d of %d projects", done, total)
	}
	return view
}

// ProjectsDone are how many of a server's projects it has read, and of how many.
func ProjectsDone(progress languageserver.Progress) (int, int) {
	if progress.Total > 0 {
		return progress.Done, progress.Total
	}
	done := 0
	for _, project := range progress.Projects {
		if project.State == "read" || project.State == "imported" {
			done++
		}
	}
	return done, len(progress.Projects)
}

// Elapsed is how long a working server has been at it, "" for one that is not working.
func (view View) Elapsed(now time.Time) string {
	if view.Client == nil || view.State == Ready {
		return ""
	}
	return Clock(now.Sub(view.Progress.Started))
}

// StatusOf says what one server is doing: "jdtls · indexing 45 % · 0:40", or "gopls ready".
func StatusOf(name string, progress languageserver.Progress, now time.Time) string {
	if progress.Phase == "ready" {
		return name + " ready"
	}
	doing := progress.Phase
	if detail := progress.Detail; detail != "" && !strings.HasSuffix(strings.TrimSpace(detail), "%") {
		doing += " " + detail
	}
	if progress.Phase == "importing" && progress.Total > 1 {
		doing += fmt.Sprintf(" (%d of %d)", progress.Done, progress.Total)
	}
	if progress.Percent >= 0 {
		doing += " " + strconv.Itoa(progress.Percent) + " %"
	}
	return name + " · " + doing + " · " + Clock(now.Sub(progress.Started))
}

// Clock writes a time as minutes and seconds: 3:07.
func Clock(length time.Duration) string {
	seconds := int(length.Seconds())
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
