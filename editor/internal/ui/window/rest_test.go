package window

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/ui/viewer"
)

func TestAServerNotAskedForAWhileRestsAndAQuestionWakesIt(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	application.servers.Rest = 300 * time.Millisecond
	window := newWindow(test, application)
	key := "fakels " + application.workspace.Projects[0].Path
	first := application.servers.Running(key)
	if first == nil {
		test.Fatal("no server runs for lamp.go")
	}
	for attempt := 0; attempt < 200 && application.servers.Running(key) != nil; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	select {
	case <-first.Done():
	case <-time.After(5 * time.Second):
		test.Fatal("the server unasked still runs")
	}
	window.Frames(2)
	if application.servers.Running(key) != nil || serversSay(application) != "fakels Resting" {
		test.Fatalf("with lamp.go still open, the servers panel says %q", serversSay(application))
	}
	application.GoToDefinition(viewer.Place{Line: 2, Column: 5})
	// it starts once the one resting has ended, as both share the data folder
	for attempt := 0; attempt < 200 && application.servers.Running(key) == nil; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	if again := application.servers.Running(key); again == nil || again == first {
		test.Errorf("a question did not wake the server: the servers panel says %q", serversSay(application))
	}
	if crashes := application.servers.Crashes("fakels"); crashes != 0 {
		test.Errorf("resting was taken for %d crashes", crashes)
	}
}

func TestTheServersPanelShowsWhatAServerTakesAndStopsIt(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	window := newWindow(test, application)
	key := "fakels " + application.workspace.Projects[0].Path
	client := application.servers.Running(key)
	application.serversPanel.Open()
	for attempt := 0; attempt < 200 && application.servers.Usage(key) == ""; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	window.Frames(1)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "· memory ") {
		test.Fatalf("the panel shows %q", shown)
	}
	clickText(test, window, "Stop")
	window.Frames(1)
	select {
	case <-client.Done():
	case <-time.After(5 * time.Second):
		test.Fatal("the server stopped from the panel still runs")
	}
	if serversSay(application) != "fakels Resting" {
		test.Errorf("the servers panel says %q", serversSay(application))
	}
}

func TestAServerWokenWhileTheOneBeforeSavesStartsOnceItHasEnded(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	servers := fakeGo(test, log)
	servers[0].Environment = append(servers[0].Environment, "FAKE_LSP_SLOW_EXIT=800")
	application := readerWithServers(test, "lighthouse/src/lamp.go", servers)
	window := newWindow(test, application)
	key := "fakels " + application.workspace.Projects[0].Path
	first := application.servers.Running(key)
	application.servers.Pause(key, first)
	application.GoToDefinition(viewer.Place{Line: 2, Column: 5})
	for attempt := 0; attempt < 300 && application.servers.Running(key) == nil; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	content, _ := os.ReadFile(log)
	saved, again := strings.Index(string(content), "saved"), strings.LastIndex(string(content), "initialize")
	if application.servers.Running(key) == nil || saved < 0 || again < saved {
		test.Errorf("the server woke before the one resting had saved: it logged %q", content)
	}
}

func TestAServerStillImportingNeverRests(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	servers := fakeGo(test, log)
	servers[0].Ready.Status = "ServiceReady" // never sent: it imports for as long as the test runs
	application := readerWithServers(test, "lighthouse/src/lamp.go", servers)
	application.servers.Rest = 100 * time.Millisecond
	window := newWindow(test, application)
	key := "fakels " + application.workspace.Projects[0].Path
	importing := application.servers.Running(key)
	if importing == nil {
		test.Fatal("no server runs for lamp.go")
	}
	for attempt := 0; attempt < 60; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	if application.servers.Running(key) != importing {
		test.Error("a server still importing the projects was stopped to rest, throwing its import away")
	}
}

// A server woken in the root it rested in starts clean: the open file is told to it again, and
// the panel no longer says it rests.
func TestAServerWokenInTheSameRootIsToldTheOpenFileAndNoLongerRests(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	window := newWindow(test, application)
	key := "fakels " + application.workspace.Projects[0].Path
	first := application.servers.Running(key)
	application.servers.Pause(key, first)
	<-first.Done()
	application.GoToDefinition(viewer.Place{Line: 2, Column: 5})
	for attempt := 0; attempt < 300 && application.servers.Running(key) == nil; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	again := application.servers.Running(key)
	if again == nil || again == first {
		test.Fatalf("the question did not wake the server: the panel says %q", serversSay(application))
	}
	for attempt := 0; attempt < 200 && !again.IsOpen(filepath.Join(application.workspace.Projects[0].Path, "src", "lamp.go")); attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	window.Frames(2)
	if content, _ := os.ReadFile(log); strings.Count(string(content), "textDocument/didOpen") < 2 {
		test.Errorf("the open file was told once, to the first server only: it logged %q", content)
	}
	if said := serversSay(application); strings.Contains(said, "Resting") {
		test.Errorf("the server woken still shows as resting: %q", said)
	}
}
