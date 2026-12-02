package fleet

import (
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// quietModels are a window with no projects, which never reads any, and the toasts it says.
func quietModels() (Models, *[]string) {
	opened, toasts := workspace.New("", false), &[]string{}
	return Models{Workspace: &opened, InSight: func(*project.Project) bool { return true },
		Toast: func(words string) { *toasts = append(*toasts, words) }}, toasts
}

// quiet are the models of a window with no projects, its toasts dropped.
func quiet() Models {
	models, _ := quietModels()
	return models
}

func TestAFileNoServerReadsStartsNothing(test *testing.T) {
	table := []languageserver.Server{{Name: "lampls", Command: "no-such-lamp-server-here", Languages: []string{"go"}}}
	fleet := New(Settings{Table: table}, quiet(), work.New(true, func() {}), func() {})
	open := OpenFile{Project: "/lighthouse", Path: "/lighthouse/notes.txt", Document: &document.Document{Text: "a note"}}
	if client, _ := fleet.Serve(open); client != nil || fleet.Starting("lampls") {
		test.Fatal("a text file started a server")
	}
	if _, _, why := fleet.Asked(open, true); why != "No language server reads this file" {
		test.Errorf("asking about a text file says %q", why)
	}
}

func TestAMissingServerIsToldOnceAndNotTriedAgain(test *testing.T) {
	table := []languageserver.Server{{Name: "lampls", Command: "no-such-lamp-server-here", Languages: []string{"go"}, Install: "brew install lampls"}}
	models, toasts := quietModels()
	fleet := New(Settings{Table: table}, models, work.New(true, func() {}), func() {})
	open := OpenFile{Project: "/lighthouse", Path: "/lighthouse/lamp.go", Document: &document.Document{Text: "package lamp"}}
	for range 3 {
		fleet.Serve(open)
		fleet.work.Take()
	}
	if views := fleet.Views(); len(views) != 1 || views[0].Headline != "Not installed" || len(*toasts) != 1 {
		test.Fatalf("the views are %+v, told %q", views, *toasts)
	}
	if _, _, why := fleet.Asked(open, true); why != "lampls is not installed: brew install lampls" {
		test.Errorf("asking says %q", why)
	}
}

// A server at work shows a clock, so the window is woken as each second starts, with nothing else to wake it.
func TestAServerAtWorkWakesTheWindowAsTheNextSecondStarts(test *testing.T) {
	woken := make(chan struct{}, 1)
	fleet := New(Settings{}, quiet(), work.New(true, func() {}), func() {
		select {
		case woken <- struct{}{}:
		default:
		}
	})
	fleet.at("lampls").client = &languageserver.Client{} // never ready: it is starting
	if views := fleet.Views(); len(views) != 1 || views[0].State != Starting {
		test.Fatalf("the views are %+v, want one server starting", views)
	}
	select {
	case <-woken:
	case <-time.After(2 * time.Second):
		test.Error("the window was not woken within the next second")
	}
}

// countingHome is a build tool home with a fixed number of daemons running.
type countingHome struct{ running int }

func (countingHome) Prepare(string) []string            { return nil }
func (home countingHome) StopDaemons(string) int        { return home.running }
func (home countingHome) Daemons(dataFolder string) int { return home.running }

// Only a server's own home is counted and stopped: the person's daemons serve their builds and IDE.
func TestOnlyAServerWithAHomeOfItsOwnHasItsDaemonsCounted(test *testing.T) {
	help := ImportHelp{Home: countingHome{running: 2}}
	helped := languageserver.Server{Import: languageserver.Import{OwnHome: true}}
	if home := help.homeOf(helped, "/data"); home == nil || home.Daemons("/data") != 2 {
		test.Errorf("a server with its own home has %v, want the home with 2 daemons", home)
	}
	shared := helped
	shared.Import.OwnHome = false
	if home := help.homeOf(shared, "/data"); home != nil {
		test.Error("a server sharing the person's home would have their daemons counted and stopped")
	}
}
