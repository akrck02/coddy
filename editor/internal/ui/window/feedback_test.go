package window

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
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
	application := newReader(Settings{Servers: []languageserver.Server{
		{Name: "kotlin-lsp", Command: "kotlin-lsp", Languages: []string{"kotlin"}},
		{Name: "jdtls", Command: "jdtls", Languages: []string{"java"}}}})
	importing := fleet.ViewOf(languageserver.Progress{Phase: "importing", Percent: -1, Done: 9, Total: 16})
	importing.Name = "kotlin-lsp"
	if words := application.shortStatus(importing); words != "Kotlin · importing 9/16" {
		test.Errorf("an import says %q", words)
	}
	indexing := fleet.ViewOf(languageserver.Progress{Phase: "indexing", Percent: 45})
	indexing.Name = "jdtls"
	if words := application.shortStatus(indexing); words != "Java · indexing 45 %" {
		test.Errorf("an index says %q", words)
	}
}

func TestAProjectLeftOutOfTheServersIsToldWithWhy(test *testing.T) {
	folder, log := makeRepository(test), filepath.Join(test.TempDir(), "log")
	addHarbour(test, folder)
	wrapper := filepath.Join(folder, "harbour", "gradle", "wrapper")
	_ = os.MkdirAll(wrapper, 0o755)
	_ = os.WriteFile(filepath.Join(wrapper, "gradle-wrapper.properties"),
		[]byte("distributionUrl=https\\://services.gradle.org/distributions/gradle-4.10.3-bin.zip\n"), 0o644)
	servers := []languageserver.Server{{Name: "fakels", Command: fakeServer(test), Languages: []string{"go"}, OnePerWindow: true,
		ReadsAll: true, Import: languageserver.Import{OwnHome: true}, Environment: []string{"FAKE_LSP_LOG=" + log}}}
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Servers: servers})
	test.Cleanup(application.servers.Stop)
	newWindow(test, application).Frames(2)
	if count := application.leftOutCount(); count != 1 {
		test.Errorf("the status bar counts %d projects left out, want harbour", count)
	}
	harbour := application.ProjectIndex(filepath.Join(folder, "harbour"))
	if why := application.LeftOut(harbour); !strings.HasPrefix(why, "Its build needs Gradle 4.10.3") || !strings.Contains(why, "marked ?") {
		test.Errorf("the sidebar's mark says %q", why)
	}
	if why := application.LeftOut(application.ProjectIndex(filepath.Join(folder, "lighthouse"))); why != "" {
		test.Errorf("a project the server reads is marked left out: %q", why)
	}
	views := application.servers.Views()
	if len(views) == 0 || len(views[0].LeftOut) != 1 || views[0].LeftOut[0].Name != "harbour" {
		test.Errorf("the servers panel lists as left out %+v", views)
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
		if words, trouble := modelWords(each.fromModel, each.imported, each.kept, each.why); words != each.want || trouble != each.trouble {
			test.Errorf("%+v says %q (%v)", each, words, trouble)
		}
	}
}

// byLetters measures a text as 10 pixels a character.
func byLetters(text string) float32 { return float32(len([]rune(text))) * 10 }

func TestALongSignatureBreaksAfterItsCommas(test *testing.T) {
	signature := "class Lamp(keeper: Keeper, harbour: Harbour, quay: Quay)"
	wrapped := wrapLines([]string{signature}, 300, byLetters)
	if len(wrapped) < 2 || !strings.HasSuffix(wrapped[0], ",") {
		test.Fatalf("it broke into %q", wrapped)
	}
	for _, line := range wrapped {
		if byLetters(line) > 300 {
			test.Errorf("%q is wider than the card", line)
		}
	}
	if joined := strings.Join(strings.Fields(strings.Join(wrapped, " ")), " "); joined != signature {
		test.Errorf("wrapped, it reads %q", joined)
	}
}

func TestAWordWiderThanTheCardIsCut(test *testing.T) {
	wrapped := wrapLines([]string{strings.Repeat("Lamp", 20)}, 100, byLetters)
	for _, line := range wrapped {
		if byLetters(line) > 100 || line == "" {
			test.Errorf("a line is %q", line)
		}
	}
}

func TestLinesThatFitAreLeftAsTheyAre(test *testing.T) {
	if wrapped := wrapLines([]string{"Lamp", ""}, 300, byLetters); len(wrapped) != 2 || wrapped[0] != "Lamp" {
		test.Errorf("it gave %q", wrapped)
	}
}

func TestACardTooNarrowForAnyCharacterStillEnds(test *testing.T) {
	if wrapped := wrapLines([]string{"Keeper, Lamp"}, 5, byLetters); len(wrapped) == 0 || len(wrapped) > 40 {
		test.Errorf("it gave %d lines", len(wrapped))
	}
}
