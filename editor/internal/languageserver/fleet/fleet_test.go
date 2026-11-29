package fleet

import (
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/work"
)

// quietHost is a window with no projects, which never reads any.
type quietHost struct{ toasts []string }

func (host *quietHost) Loading() bool                          { return false }
func (host *quietHost) Projects() []*project.Project           { return nil }
func (host *quietHost) InSight(*project.Project) bool          { return true }
func (host *quietHost) LoadOptions(string) project.LoadOptions { return project.LoadOptions{} }
func (host *quietHost) Toast(words string)                     { host.toasts = append(host.toasts, words) }

func TestAFileNoServerReadsStartsNothing(test *testing.T) {
	table := []languageserver.Server{{Name: "lampls", Command: "no-such-lamp-server-here", Languages: []string{"go"}}}
	fleet := New(Settings{Table: table}, &quietHost{}, work.New(true, func() {}), func() {})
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
	host := &quietHost{}
	fleet := New(Settings{Table: table}, host, work.New(true, func() {}), func() {})
	open := OpenFile{Project: "/lighthouse", Path: "/lighthouse/lamp.go", Document: &document.Document{Text: "package lamp"}}
	for range 3 {
		fleet.Serve(open)
		fleet.work.Take()
	}
	if !fleet.Missing("lampls") || len(host.toasts) != 1 {
		test.Fatalf("missing %v, told %q", fleet.Missing("lampls"), host.toasts)
	}
	if _, _, why := fleet.Asked(open, true); why != "lampls is not installed: brew install lampls" {
		test.Errorf("asking says %q", why)
	}
}

// A server at work shows a clock, so the window is woken as each second starts, with nothing else to wake it.
func TestAServerAtWorkWakesTheWindowAsTheNextSecondStarts(test *testing.T) {
	woken := make(chan struct{}, 1)
	fleet := New(Settings{}, &quietHost{}, work.New(true, func() {}), func() {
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
