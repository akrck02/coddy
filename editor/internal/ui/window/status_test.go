package window

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/go-ui/uitest"
)

func TestAQuestionSaysWhatItWaitsFor(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log, "FAKE_LSP_BUSY=3000"))
	window := newWindow(test, application)
	client := application.servers.Running("fakels " + application.workspace.Projects[0].Path)
	for deadline := time.Now().Add(2 * time.Second); client != nil && !client.Busy() && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
	}
	if client == nil || client.Ready() {
		test.Fatalf("the fake server runs as %v, and should be busy", client)
	}
	application.waiting.For(client)
	window.Frames(1)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "Waiting for fakels · importing") {
		test.Errorf("while the server works the window shows %q", shown)
	}
	if status := serversSay(application); !strings.HasPrefix(status, "fakels Importing") {
		test.Errorf("the servers panel says %q", status)
	}
}

func TestAClickOnAServerOpensWhatItDoesProjectByProject(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log, "FAKE_LSP_BUSY=3000"))
	window := newWindow(test, application)
	if err := window.Resize(1600, 800); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	client := application.servers.Running("fakels " + application.workspace.Projects[0].Path)
	for deadline := time.Now().Add(2 * time.Second); client != nil && !client.Busy() && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
	}
	window.Frames(1)
	button, err := window.Element("Language servers")
	if err != nil {
		test.Fatal(err)
	}
	window.ClickAt(button.Rect.X+button.Rect.Width/2, button.Rect.Y+button.Rect.Height/2)
	window.Frames(2)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "fakels") ||
		!strings.Contains(shown, "Go") || !strings.Contains(shown, "Importing") {
		test.Fatalf("the servers' popover shows %q", shown)
	}
	if details, err := window.Element("Details…"); err != nil || details.Rect.Right() > 1600 {
		test.Fatalf("the popover's button is at %v (%v), past the window's edge", details.Rect, err)
	}
	clickText(test, window, "Details…")
	window.Frames(2)
	shown := strings.Join(window.Texts(), " ")
	if !application.serversPanel.IsOpen() || !strings.Contains(shown, "Language servers") || strings.Contains(shown, "Importing with Gradle") {
		test.Fatalf("the servers panel shows %q, want the server's state and no messages yet", shown)
	}
	clickText(test, window, "Show details")
	window.Frames(2)
	shown = strings.Join(window.Texts(), " ")
	if !strings.Contains(shown, "lighthouse") || !strings.Contains(shown, "Importing with Gradle") {
		test.Errorf("the details show %q", shown)
	}
}

// clickText clicks the text the last frame drew that starts with some words.
func clickText(test *testing.T, window *uitest.Window, start string) {
	test.Helper()
	for _, text := range window.Texts() {
		if !strings.HasPrefix(text, start) {
			continue
		}
		found, err := window.Element(text)
		if err != nil {
			test.Fatal(err)
		}
		window.ClickAt(found.Rect.X+found.Rect.Width/2, found.Rect.Y+found.Rect.Height/2)
		return
	}
	test.Fatalf("no text starts with %q: %q", start, window.Texts())
}

// busyServer is the fake server of lighthouse once it reports the work it was given.
func busyServer(test *testing.T, application *Window) *languageserver.Client {
	test.Helper()
	client := application.servers.Running("fakels " + application.workspace.Projects[0].Path)
	for deadline := time.Now().Add(2 * time.Second); client != nil && !client.Busy() && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
	}
	if client == nil || client.Ready() {
		test.Fatalf("the fake server runs as %v, and should be busy", client)
	}
	return client
}

func TestTheNoteOfAQuestionWaitingGoesOnceItsServerHasReadTheProjects(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log, "FAKE_LSP_BUSY=1000"))
	window := newWindow(test, application)
	application.waiting.For(busyServer(test, application))
	waits := func() bool { return strings.Contains(strings.Join(window.Texts(), " "), "Waiting for fakels") }
	window.Frames(1)
	if !waits() {
		test.Fatalf("while the server works the window shows %q", window.Texts())
	}
	if !framesUntil(window, func() bool { return !waits() }) {
		test.Errorf("the server has read the projects and the window still shows %q", window.Texts())
	}
}

// A question waiting for a server that took two minutes the time before says about how long is left.
func TestAQuestionWaitingSaysHowLongIsLeftByTheTimeBefore(test *testing.T) {
	log, data := filepath.Join(test.TempDir(), "log"), test.TempDir()
	servers := fakeGo(test, log, "FAKE_LSP_BUSY=3000")
	servers[0].DataFlag = "--data"
	if err := os.MkdirAll(filepath.Join(data, "fakels"), 0o755); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "fakels", "reading-took"), []byte("120"), 0o644); err != nil {
		test.Fatal(err)
	}
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Servers: servers, ServerData: data})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	application.waiting.For(busyServer(test, application))
	window.Frames(1)
	if took := serverView(application, "fakels").LastReading; took != 2*time.Minute {
		test.Fatalf("the servers panel knows the server took %v last time, want 2m0s", took)
	}
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "Waiting for fakels") || !strings.Contains(shown, "min left") {
		test.Errorf("a server that took 2 minutes last time is waited for with %q, want about 2 min left", shown)
	}
}
