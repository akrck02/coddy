package fleet

import (
	"fmt"
	"maps"
	"path/filepath"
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
	Models      ModelsRead
	// BuildTool names, for a server that imports builds, the tool it imports with ("Gradle")
	BuildTool string
}

// ModelsRead are how a server given its projects' models read them: how many from their kept
// model and how many imported, when the models were last kept, and why not ("" when they were).
type ModelsRead struct {
	FromModel, Imported int
	KeptAt              time.Time
	Why                 string
}

// LeftOutProject is a project a server does not read, and why.
type LeftOutProject struct{ Name, Why string }

// shownViews are the views made last and what they were made from, so an unchanged frame makes nothing.
type shownViews struct {
	made     bool
	revision int    // the fleet's revision
	versions uint64 // the running servers' versions, added up: each only grows
	second   int64  // the second the views were made in, while a server is at work; else 0
	projects []*project.Project
	views    []View
}

// Views are every server the fleet knows of, sorted by name, remade only when something changes.
// The slice is kept, so callers must not change it.
func (fleet *Fleet) Views() []View {
	shown := &fleet.shown
	versions, second, projects := fleet.runningVersions(), shown.workingSecond(), fleet.models.Workspace.Projects
	if shown.made && shown.revision == fleet.revision && shown.versions == versions && shown.second == second &&
		slices.Equal(shown.projects, projects) {
		return shown.views
	}
	shown.views = fleet.makeViews()
	before := shown.second
	shown.made, shown.revision, shown.versions, shown.second = true, fleet.revision, versions, shown.workingSecond()
	shown.projects = append(shown.projects[:0], projects...)
	if shown.second != 0 && shown.second != before {
		fleet.wakeNextSecond() // once a second: a remake within it has a frame coming already
	}
	return shown.views
}

// wakeNextSecond asks for a frame as the next second starts, so the clock of a server at work moves.
func (fleet *Fleet) wakeNextSecond() {
	now := time.Now()
	time.AfterFunc(now.Truncate(time.Second).Add(time.Second).Sub(now), fleet.wake)
}

// touched tells the views that a map they are made from changed.
func (fleet *Fleet) touched() { fleet.revision++ }

// runningVersions are the running servers' versions added up: as each only grows, the sum changes with any.
func (fleet *Fleet) runningVersions() uint64 {
	var sum uint64
	for _, each := range fleet.places {
		if each.client != nil {
			sum += each.client.Version()
		}
	}
	return sum
}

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
		if client := fleet.places[key].client; client != nil {
			view := RunningView(client)
			each := fleet.places[key]
			view.Key, view.LeftOut, view.LastReading = key, fleet.leftOutOf(client.Server), each.lastReading
			if imports := client.Server.Import; imports.OwnHome || imports.Models != nil {
				view.BuildTool = fleet.help.Tool
			}
			view.Models = ModelsRead{FromModel: len(each.models.StandIns), Imported: len(each.models.ToImport),
				KeptAt: each.modelsAt, Why: each.modelsErr}
			add(view)
		}
	}
	for _, key := range keys {
		if each := fleet.places[key]; each.starting {
			add(View{Key: key, Name: each.name, State: Starting, Headline: "Starting", Fraction: -1})
		}
	}
	for name, server := range fleet.servers {
		if other := server.waitsOn; other != "" {
			add(View{Name: name, State: Starting, Headline: "Waits for " + other, Fraction: -1,
				Why: "It starts once " + other + " has imported the projects, so the two do not import at once."})
		}
	}
	fleet.addStoppedViews(add)
	sort.SliceStable(views, func(first, second int) bool { return views[first].Name < views[second].Name })
	return views
}

// addStoppedViews adds the servers that do not run: resting, not installed, or failed.
func (fleet *Fleet) addStoppedViews(add func(View)) {
	for _, each := range fleet.places {
		if each.resting {
			add(View{Name: each.name, State: Resting, Headline: "Resting", Fraction: -1,
				Why: "Stopped while nobody asks it anything: following a name or asking its uses starts it again."})
		}
	}
	for name, server := range fleet.servers {
		if server.missing != nil {
			add(fleet.missingView(name, *server.missing))
		}
	}
	for name, server := range fleet.servers {
		if server.failed != "" {
			add(View{Name: name, State: Broken, Headline: "Did not start", Fraction: -1, Why: server.failed})
		}
	}
}

// missingView is a server not installed: being installed, or how to install it.
func (fleet *Fleet) missingView(name string, missing missingServer) View {
	if missing.installing {
		return View{Name: name, State: Starting, Headline: "Installing", Fraction: -1,
			Why: "Running " + fleet.InstallCommand(name) + "…"}
	}
	view := View{Name: name, State: Broken, Headline: "Not installed", Fraction: -1,
		Why: "Install it with: " + fleet.InstallCommand(name), Installable: missing.installable}
	if why := missing.installFailed; why != "" {
		view.Headline, view.Why = "Install failed", why
	}
	return view
}

// leftOutOf are the projects of a server's languages whose build it cannot import.
func (fleet *Fleet) leftOutOf(server languageserver.Server) []LeftOutProject {
	if !server.Import.OwnHome {
		return nil
	}
	var left []LeftOutProject
	for _, project := range fleet.models.Workspace.Projects {
		if why := fleet.cannotImport[project.Path]; why != "" && hasFileOf(project, server) {
			left = append(left, LeftOutProject{Name: filepath.Base(project.Path), Why: why})
		}
	}
	sort.Slice(left, func(first, second int) bool { return left[first].Name < left[second].Name })
	return left
}

// RunningView is a running server: ready, or what it works on and how far it is. Its key is "".
func RunningView(client *languageserver.Client) View {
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
