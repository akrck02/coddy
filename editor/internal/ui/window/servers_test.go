package window

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

var (
	fakeOnce sync.Once
	fakePath string
	fakeErr  error
)

// fakeServer builds the fake language server of the lsp package once, and gives its path.
func fakeServer(test testing.TB) string {
	test.Helper()
	fakeOnce.Do(func() {
		folder, err := os.MkdirTemp("", "fakeserver")
		if err != nil {
			fakeErr = err
			return
		}
		fakePath = filepath.Join(folder, "fakeserver")
		output, err := exec.Command("go", "build", "-o", fakePath, "../../languageserver/testdata/fakeserver").CombinedOutput()
		if err != nil {
			fakeErr = errors.New(err.Error() + "\n" + string(output))
		}
	})
	if fakeErr != nil {
		test.Fatalf("building the fake server: %v", fakeErr)
	}
	return fakePath
}

// serversSay is each server's name and headline, as the servers panel shows them: "fakels Resting".
func serversSay(application *Window) string {
	var said []string
	for _, view := range application.servers.Views() {
		said = append(said, view.Name+" "+view.Headline)
	}
	return strings.Join(said, ", ")
}

// serverView is how the panel shows a server, by name; a zero View when it shows none.
func serverView(application *Window, name string) fleet.View {
	for _, view := range application.servers.Views() {
		if view.Name == name {
			return view
		}
	}
	return fleet.View{}
}

// runningCount is how many servers the panel shows running.
func runningCount(application *Window) int {
	count := 0
	for _, view := range application.servers.Views() {
		if view.Client != nil {
			count++
		}
	}
	return count
}

// fakeGo is a table with the fake server reading Go, logging what it receives to the file given.
func fakeGo(test *testing.T, log string, environment ...string) []languageserver.Server {
	return []languageserver.Server{{Name: "fakels", Command: fakeServer(test), Languages: []string{"go"},
		RootMarkers: []string{"go.mod"}, Install: "go build fakeserver",
		Import:       languageserver.Import{Log: languageserver.ImportLog{Method: "intellij/importLog", Prefix: "Importing with Gradle: "}},
		StatusMethod: "language/status", Environment: append([]string{"FAKE_LSP_LOG=" + log}, environment...)}}
}

// logSays waits a moment for the fake server's log to hold a line, as it writes from its own process.
func logSays(test *testing.T, log, line string) bool {
	test.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		content, _ := os.ReadFile(log)
		if strings.Contains(string(content), line) {
			return true
		}
	}
	return false
}

// readerWithServers opens a file of the lighthouse repository with the fake server for Go.
func readerWithServers(test *testing.T, open string, servers []languageserver.Server) *Window {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: open, Servers: servers})
	test.Cleanup(application.servers.Stop)
	return application
}

func TestAServerStartsOnFirstUse(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/notes.txt", fakeGo(test, log))
	window := newWindow(test, application)
	if runningCount(application) != 0 {
		test.Fatal("a server started before a file of its language was opened")
	}
	application.OpenFile(workspace.FileReference{Project: 0, Path: "src/lamp.go"})
	window.Frames(2)
	if runningCount(application) != 1 || !logSays(test, log, "opened lamp.go package lamp") {
		test.Fatalf("opening lamp.go ran %d servers", runningCount(application))
	}
	if !strings.Contains(serversSay(application), "fakels") {
		test.Errorf("the servers panel says %q of the servers", serversSay(application))
	}
	application.keyboard.Focus = pane.ViewerFocus
	application.viewer.SetMode(viewer.FileView)
	typeText(window, "go")
	press(window, input.KeyEnter)
	window.Frames(1)
	if !logSays(test, log, "changed lamp.go go") {
		test.Error("the server was not told of the edit")
	}
}

func TestServersStopWithTheWindow(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	newWindow(test, application)
	client := application.servers.Running("fakels " + application.workspace.Projects[0].Path)
	if client == nil {
		test.Fatalf("no server runs for lamp.go: %s", serversSay(application))
	}
	application.Closed()
	select {
	case <-client.Done():
	case <-time.After(5 * time.Second):
		test.Fatal("the server still runs after the window closed")
	}
	if !logSays(test, log, "shutdown") || !logSays(test, log, "exit") {
		test.Error("the server was not asked to shut down and exit")
	}
}

func TestAMissingServerIsNamed(test *testing.T) {
	servers := []languageserver.Server{{Name: "nols", Command: "no-such-language-server", Languages: []string{"go"},
		Install: "brew install nols"}}
	application := readerWithServers(test, "lighthouse/notes.txt", servers)
	window := newWindow(test, application)
	application.OpenFile(workspace.FileReference{Project: 0, Path: "src/lamp.go"})
	window.Frames(1)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "nols is not installed: brew install nols") {
		test.Errorf("the window shows %q", shown)
	}
	if application.projects.serversWrote.Snapshot(application.workspace.Projects[0].Path) != nil {
		test.Error("a server that never ran left a snapshot, which would take later changes for its own")
	}
	if serversSay(application) != "nols Not installed" {
		test.Errorf("the servers panel says %q", serversSay(application))
	}
}

// writingServer is the fake Go server for the whole window, writing .classpath in each project.
func writingServer(test *testing.T) []languageserver.Server {
	return []languageserver.Server{{Name: "fakels", Command: fakeServer(test), Languages: []string{"go"}, OnePerWindow: true,
		Environment: []string{"FAKE_LSP_WRITES=.classpath"}}}
}

func TestFilesWrittenByAServerAreNotChanges(test *testing.T) {
	record, folder := filepath.Join(test.TempDir(), "wrote.json"), makeRepository(test)
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Servers: writingServer(test), ServersWrote: record})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	application.viewer.SetMode(viewer.FileView)
	typeText(window, "// lit\n")
	press(window, input.KeyS, input.KeySuper)
	if saved, _ := os.ReadFile(filepath.Join(folder, "lighthouse", "src", "lamp.go")); !strings.HasPrefix(string(saved), "// lit") {
		test.Fatalf("lamp.go was not saved: %q", saved)
	}
	application.projects.refreshAll()
	window.Frames(2)
	project := application.workspace.Projects[0]
	if _, changed := project.ChangeOf(".classpath"); changed || len(project.ServerFiles) != 1 || project.ServerFiles[0].Server != "fakels" {
		test.Fatalf("the server's .classpath is a change (%t); its files are %+v", changed, project.ServerFiles)
	}
	if _, changed := project.ChangeOf("src/lamp.go"); !changed || len(project.Changes) != 3 {
		test.Errorf("the person's changes are %v, want the 3 of the branch, lamp.go saved among them", project.ChangedPaths())
	}
	again := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true, ServersWrote: record})
	newWindow(test, again)
	if _, changed := again.workspace.Projects[0].ChangeOf(".classpath"); changed {
		test.Error("after a restart, the server's .classpath counts as a change")
	}
}

func TestFilesWrittenByAServerAreListed(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Servers: writingServer(test)})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	application.projects.refreshAll()
	window.Frames(2)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "fakels · 1") {
		test.Fatalf("the project shows no badge of the server's files: %q", shown)
	}
	application.ShowServerFiles(0)
	window.Frames(1)
	if hits := application.finder.Hits; len(hits) != 1 || hits[0].Path != ".classpath" || !strings.HasPrefix(hits[0].Text, "new while fakels ran") {
		test.Fatalf("the list of the server's files is %+v", hits)
	}
	press(window, input.KeyEnter)
	if application.viewer.Reference.Path != ".classpath" || application.viewer.Document == nil {
		test.Errorf("Enter opened %q, want .classpath", application.viewer.Reference.Path)
	}
}

func TestACommitWhileAServerRunsStaysAChange(test *testing.T) {
	folder := makeRepository(test)
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Servers: writingServer(test)})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	repository := filepath.Join(folder, "lighthouse")
	os.WriteFile(filepath.Join(repository, "src", "keeper.go"), []byte("package lamp\n\ntype Keeper struct{ Night bool }\n"), 0o644)
	for _, arguments := range [][]string{{"add", "src/keeper.go"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "night"}} {
		command := exec.Command("git", arguments...)
		command.Dir = repository
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
	}
	application.projects.refreshAll()
	window.Frames(2)
	if _, changed := application.workspace.Projects[0].ChangeOf("src/keeper.go"); !changed {
		test.Errorf("a commit made while the server ran left the review; the server's files are %+v", application.workspace.Projects[0].ServerFiles)
	}
}

func TestAServerThatStopsIsStartedAgain(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	window := newWindow(test, application)
	key := "fakels " + application.workspace.Projects[0].Path
	first := application.servers.Running(key)
	first.Stop() // as if it had crashed
	for attempt := 0; attempt < 100 && application.servers.Running(key) == first; attempt++ {
		time.Sleep(10 * time.Millisecond)
		window.Frames(1)
	}
	window.Frames(2)
	if again := application.servers.Running(key); again == nil || again == first {
		test.Fatalf("after it stopped, the server runs as %v (the first was %p)", again, first)
	}
}

func TestAProjectWhereOnlyAServerWroteStaysListed(test *testing.T) {
	application := newReader(Settings{Synchronous: true})
	application.sidebar.SetChangedFilter(true)
	project := &project.Project{Loaded: true, ServerFiles: []project.ServerFile{{Path: ".classpath", Server: "jdtls"}}}
	if application.projects.Hidden(project) {
		test.Error("a project with only a server's files is hidden, and its badge with it")
	}
}

func TestAServerThatNeedsMoreFreeSpaceThanTheDiskHasDoesNotStart(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	servers := fakeGo(test, log)
	servers[0].DataFlag, servers[0].Index.NeedsFreeGigabytes = "--data", 10
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Servers: servers, ServerData: test.TempDir()})
	test.Cleanup(application.servers.Stop)
	application.servers.FreeSpace = func(string) (uint64, error) { return 3 << 30, nil }
	window := newWindow(test, application)
	window.Frames(1)
	if runningCount(application) != 0 {
		test.Fatal("the server started on a disk too full for it")
	}
	why := serverView(application, "fakels").Why
	if !strings.Contains(why, "it needs 10.0 GB free") || !strings.Contains(why, "which has 3.0 GB") || !strings.Contains(why, "-server-data") {
		test.Errorf("the reader says %q", why)
	}
}

func TestAServerWaitsForAnotherToHaveImportedTheProjects(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	first := fakeGo(test, log, "FAKE_LSP_READY=ServiceReady")[0]
	first.Ready.Status = "ServiceReady"
	second := languageserver.Server{Name: "second", Command: fakeServer(test), Languages: []string{"kotlin"}, Import: languageserver.Import{After: []string{"fakels"}}}
	application := readerWithServers(test, "lighthouse/src/lamp.go", []languageserver.Server{first, second})
	window := newWindow(test, application)
	window.Frames(1)
	project := application.workspace.Projects[0].Path
	application.servers.Start(second, "", "second", project)
	if application.servers.Starting("second") || !strings.Contains(serversSay(application), "second Waits for fakels") {
		test.Fatalf("second started while fakels imported; the status says %q", serversSay(application))
	}
	for frame := 0; frame < 100 && !strings.Contains(serversSay(application), "fakels Ready"); frame++ {
		window.Frames(1)
		time.Sleep(10 * time.Millisecond)
	}
	application.servers.Start(second, "", "second", project)
	if !application.servers.Starting("second") && application.servers.Running("second") == nil {
		test.Errorf("second did not start once fakels was ready; the status says %q", serversSay(application))
	}
}

// It runs every frame, so it must cost the same for a file of any size.
func TestServingTheOpenFileCopiesNothingWhileItIsUnchanged(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	window := newWindow(test, application)
	window.Frames(2)
	if !logSays(test, log, "opened lamp.go") {
		test.Fatal("the server was not told of lamp.go")
	}
	small := testing.AllocsPerRun(50, func() { application.servers.Serve(application.viewer.ServedFile()) })
	application.viewer.Editing.Buffer.Insert(strings.Repeat("// a line of a long file\n", 3000))
	application.servers.Serve(application.viewer.ServedFile()) // told once, as it changed
	big := testing.AllocsPerRun(50, func() { application.servers.Serve(application.viewer.ServedFile()) })
	if big > small {
		test.Errorf("serving an unchanged file of 3,000 lines allocates %v times, one of 5 lines %v", big, small)
	}
}

// A server is told of the file open only: the file left for another is closed on it.
func TestTheFileLeftIsClosedOnItsServer(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	application := readerWithServers(test, "lighthouse/src/lamp.go", fakeGo(test, log))
	window := newWindow(test, application)
	window.Frames(2)
	application.OpenFile(workspace.FileReference{Project: 0, Path: "src/beam.go"})
	window.Frames(2)
	if !logSays(test, log, "opened beam.go") || !logSays(test, log, "closed lamp.go") {
		test.Error("opening beam.go did not close lamp.go on the server")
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
	if count := application.serversPanel.LeftOutCount(); count != 1 {
		test.Errorf("the status bar counts %d projects left out, want harbour", count)
	}
	harbour := application.workspace.ProjectIndex(filepath.Join(folder, "harbour"))
	if why := application.serversPanel.LeftOut(harbour); !strings.HasPrefix(why, "Its build needs Gradle 4.10.3") || !strings.Contains(why, "marked ?") {
		test.Errorf("the sidebar's mark says %q", why)
	}
	if why := application.serversPanel.LeftOut(application.workspace.ProjectIndex(filepath.Join(folder, "lighthouse"))); why != "" {
		test.Errorf("a project the server reads is marked left out: %q", why)
	}
	views := application.servers.Views()
	if len(views) == 0 || len(views[0].LeftOut) != 1 || views[0].LeftOut[0].Name != "harbour" {
		test.Errorf("the servers panel lists as left out %+v", views)
	}
}

// The sidebar marks a project the servers leave out, and the mark opens the servers' panel, which
// says why.
func TestTheSidebarMarksAProjectLeftOutAndItsMarkOpensTheServersPanel(test *testing.T) {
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
	window := newWindow(test, application)
	window.Frames(2)
	marks := leftOutMarks(window)
	if len(marks) != 1 {
		test.Fatalf("the sidebar draws %d marks of projects left out, want harbour's", len(marks))
	}
	// resting on the row shows its enter button, which moves the mark: it is clicked where it is then
	window.MoveTo(marks[0].X+marks[0].Width/2, marks[0].Y+marks[0].Height/2)
	window.Frames(2)
	marks = leftOutMarks(window)
	window.ClickAt(marks[0].X+marks[0].Width/2, marks[0].Y+marks[0].Height/2)
	window.Frames(2)
	if !application.serversPanel.IsOpen() {
		test.Error("clicking harbour's mark does not open the servers' panel")
	}
}

// leftOutMarks are where the sidebar drew the marks of projects the servers leave out.
func leftOutMarks(window *uitest.Window) []draw2d.Rectangle {
	var marks []draw2d.Rectangle
	for _, command := range window.DrawList().Commands {
		if command.Kind == draw2d.IconKind && command.Text == "zap-off" {
			marks = append(marks, command.Area)
		}
	}
	return marks
}
