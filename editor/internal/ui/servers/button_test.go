package servers

import (
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
)

func TestTheServersButtonSaysTheReadersMode(test *testing.T) {
	ready := fleet.View{State: fleet.Ready, Fraction: 1}
	reading := fleet.View{State: fleet.Working, Fraction: 0.4}
	cases := []struct {
		views    []fleet.View
		mode     serversMode
		fraction float32
		broken   bool
	}{
		{nil, textOnly, -1, false},
		{[]fleet.View{{State: fleet.Resting, Fraction: -1}}, textOnly, -1, false},
		{[]fleet.View{ready, reading}, serversLoading, 0.4, false},
		{[]fleet.View{ready, {State: fleet.Broken, Fraction: -1}}, serversFull, 1, true},
	}
	for _, each := range cases {
		mode, fraction, broken := modeOf(each.views)
		if mode != each.mode || fraction != each.fraction || broken != each.broken {
			test.Errorf("%+v is mode %d at %v (broken %t), want %d at %v (%t)", each.views, mode, fraction, broken, each.mode, each.fraction, each.broken)
		}
	}
}

// The bar is drawn every frame while a server works, so its words must cost nothing until they change.
func TestTheWorkWordsAreMadeOnlyWhenWhatTheySayChanges(test *testing.T) {
	servers := fleet.New(fleet.Settings{Table: []languageserver.Server{{Name: "kotlin-lsp", Languages: []string{"kotlin"}}}}, fleet.Models{}, nil, nil)
	panel := New(pane.Models{}, servers)
	started := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	working := fleet.View{Name: "kotlin-lsp", Client: &languageserver.Client{}, State: fleet.Working, Headline: "Importing · 9 of 16 projects",
		Progress: languageserver.Progress{Phase: "importing", Percent: -1, Done: 9, Total: 16, Started: started}}
	views := []fleet.View{working, working}
	now := started.Add(40 * time.Second)
	if words := panel.workWordsOf(views, now); words.status != "Kotlin · importing 9/16" || words.left != "" || words.others != "+1" {
		test.Errorf("the bar says %+v", words)
	}
	if allocations := testing.AllocsPerRun(100, func() { panel.workWordsOf(views, now) }); allocations != 0 {
		test.Errorf("words unchanged cost %v allocations a frame, want 0", allocations)
	}
	views[0].Progress.Done, views[0].Headline = 10, "Importing · 10 of 16 projects"
	if words := panel.workWordsOf(views, now); words.status != "Kotlin · importing 10/16" {
		test.Errorf("after a project more the bar says %q", words.status)
	}
}

func TestTheRingIsTheMeanOfTheServersThatTellHowFarTheyAre(test *testing.T) {
	cases := []struct {
		views    []fleet.View
		fraction float32
	}{
		{[]fleet.View{{State: fleet.Working, Fraction: 0}, {State: fleet.Working, Fraction: 0.5}}, 0.25},
		{[]fleet.View{{State: fleet.Working, Fraction: -1}, {State: fleet.Starting, Fraction: 0.5}}, 0.5},
		{[]fleet.View{{State: fleet.Starting, Fraction: -1}}, -1},
	}
	for _, each := range cases {
		if _, fraction, _ := modeOf(each.views); fraction != each.fraction {
			test.Errorf("%+v rings %v, want %v", each.views, fraction, each.fraction)
		}
	}
}

func TestTheBarSpeaksOfARunningServerAtWorkAloneWithoutACountOfOthers(test *testing.T) {
	servers := fleet.New(fleet.Settings{Table: []languageserver.Server{{Name: "kotlin-lsp", Languages: []string{"kotlin"}}}}, fleet.Models{}, nil, nil)
	panel := New(pane.Models{}, servers)
	started := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	waits := fleet.View{Name: "second", State: fleet.Starting, Headline: "Waits for kotlin-lsp"}
	working := fleet.View{Name: "kotlin-lsp", Client: &languageserver.Client{}, State: fleet.Working, Headline: "Importing · 9 of 16 projects",
		Progress: languageserver.Progress{Phase: "importing", Percent: -1, Done: 9, Total: 16, Started: started}}
	if words := panel.workWordsOf([]fleet.View{waits, working}, started.Add(time.Second)); words.status != "Kotlin · importing 9/16" || words.others != "" {
		test.Errorf("a server at work beside one only waiting to start says %+v, want kotlin-lsp's words and no +1", words)
	}
}
