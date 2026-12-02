package servers

import (
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
)

func TestTheTimeLeftIsToldByHowLongItTookTheTimeBefore(test *testing.T) {
	for _, each := range []struct {
		last, elapsed time.Duration
		want          string
	}{
		{0, 10 * time.Second, ""},
		{72 * time.Second, 30 * time.Second, "~45 s"},
		{5 * time.Minute, time.Minute, "~4 min"},
		{time.Minute, 58 * time.Second, ""},
		{time.Minute, 2 * time.Minute, ""},
	} {
		if words := leftWords(each.last, each.elapsed); words != each.want {
			test.Errorf("%v taken, %v gone: %q, want %q", each.last, each.elapsed, words, each.want)
		}
	}
}

func TestTheStatusBarSaysAWorkingServerInAFewWords(test *testing.T) {
	panel := New(pane.Models{}, fleet.New(fleet.Settings{Table: []languageserver.Server{
		{Name: "kotlin-lsp", Command: "kotlin-lsp", Languages: []string{"kotlin"}},
		{Name: "jdtls", Command: "jdtls", Languages: []string{"java"}}}}, fleet.Models{}, nil, nil))
	importing := fleet.ViewOf(languageserver.Progress{Phase: "importing", Percent: -1, Done: 9, Total: 16})
	importing.Name = "kotlin-lsp"
	if words := panel.shortStatus(importing); words != "Kotlin · importing 9/16" {
		test.Errorf("an import says %q", words)
	}
	indexing := fleet.ViewOf(languageserver.Progress{Phase: "indexing", Percent: 45})
	indexing.Name = "jdtls"
	if words := panel.shortStatus(indexing); words != "Java · indexing 45 %" {
		test.Errorf("an index says %q", words)
	}
}

func TestThePanelSaysHowTheProjectsWereRead(test *testing.T) {
	at := time.Date(2026, 11, 20, 15, 4, 0, 0, time.Local)
	cases := []struct {
		fromModel, imported int
		kept                time.Time
		why, want           string
		trouble             bool
	}{
		{0, 0, time.Time{}, "", "", false},
		{19, 0, time.Time{}, "", "19 projects from their models, no Gradle", false},
		{0, 3, time.Time{}, "", "3 projects imported with Gradle; their models are kept once it is done", false},
		{16, 3, at, "", "16 projects from their models, no Gradle · 3 projects imported with Gradle, models kept at 15:04", false},
		{0, 1, at, "disk full", "1 project imported with Gradle; their models could not be kept: disk full", true},
	}
	for _, each := range cases {
		if words, trouble := modelWords("Gradle", each.fromModel, each.imported, each.kept, each.why); words != each.want || trouble != each.trouble {
			test.Errorf("%+v says %q (%v)", each, words, trouble)
		}
	}
}

func TestModelWordsNameNoToolWhenTheHelpNamesNone(test *testing.T) {
	words, _ := modelWords("", 16, 3, time.Time{}, "")
	if want := "16 projects from their models · 3 projects imported; their models are kept once it is done"; words != want {
		test.Errorf("without a tool the models line says %q, want %q", words, want)
	}
}

func TestOnlyAServerAtWorkThatWasTimedSaysHowLongIsLeft(test *testing.T) {
	now := time.Now()
	view := fleet.View{Client: &languageserver.Client{}, State: fleet.Working, LastReading: 2 * time.Minute,
		Progress: languageserver.Progress{Started: now.Add(-30 * time.Second)}}
	if left := timeLeft(view, now); left != "~2 min" {
		test.Errorf("a server at work 30 s into 2 min says %q left, want ~2 min", left)
	}
	for _, state := range []fleet.State{fleet.Ready, fleet.Broken} {
		view.State = state
		if left := timeLeft(view, now); left != "" {
			test.Errorf("a server in state %v says %q left, want nothing", state, left)
		}
	}
	view.State, view.Client = fleet.Working, nil
	if left := timeLeft(view, now); left != "" {
		test.Errorf("a server not running says %q left, want nothing", left)
	}
}

func TestAMinuteLeftIsSaidInMinutes(test *testing.T) {
	if words := leftWords(2*time.Minute, time.Minute); words != "~1 min" {
		test.Errorf("a minute left says %q, want ~1 min", words)
	}
}

func TestTheTimeBeforeIsSaidOnlyOfARunningServerThatWasTimed(test *testing.T) {
	timed := fleet.View{Client: &languageserver.Client{}, LastReading: 72 * time.Second}
	if words := lastTime(timed); words != "last time 1:12" {
		test.Errorf("a server that took 72 s says %q, want last time 1:12", words)
	}
	if words := lastTime(fleet.View{Client: &languageserver.Client{}}); words != "" {
		test.Errorf("a server never timed says %q", words)
	}
	if words := lastTime(fleet.View{LastReading: 72 * time.Second}); words != "" {
		test.Errorf("a server not running says %q", words)
	}
}

func TestOneProjectSaysItsPercentageAndNotACountOfOne(test *testing.T) {
	panel := New(pane.Models{}, fleet.New(fleet.Settings{Table: []languageserver.Server{
		{Name: "jdtls", Command: "jdtls", Languages: []string{"java"}}}}, fleet.Models{}, nil, nil))
	alone := fleet.ViewOf(languageserver.Progress{Phase: "importing", Percent: 0, Done: 0, Total: 1})
	alone.Name = "jdtls"
	if words := panel.shortStatus(alone); words != "Java · importing 0 %" {
		test.Errorf("one project just begun says %q, want Java · importing 0 %%", words)
	}
}
