package window

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

// addHarbour adds a repository whose Go file uses Keeper, declared in the lighthouse repository.
func addHarbour(test *testing.T, folder string) {
	test.Helper()
	repository := filepath.Join(folder, "harbour")
	if err := os.MkdirAll(filepath.Join(repository, "src"), 0o755); err != nil {
		test.Fatal(err)
	}
	use := "package harbour\n\n// a keeper for the harbour\nvar keeper = lamp.Keeper{}\n"
	if err := os.WriteFile(filepath.Join(repository, "src", "use.go"), []byte(use), 0o644); err != nil {
		test.Fatal(err)
	}
	for _, arguments := range [][]string{{"init", "-q", "-b", "main"}, {"add", "."}, {"commit", "-q", "-m", "start"}} {
		command := exec.Command("git", arguments...)
		command.Dir = repository
		command.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
	}
}

// followingNames opens harbour's use.go, edited, with one fake server for every Go project of the window.
func followingNames(test *testing.T) (*Window, *uitest.Window) {
	folder := makeRepository(test)
	addHarbour(test, folder)
	servers := []languageserver.Server{{Name: "fakels", Command: fakeServer(test), Languages: []string{"go"}, OnePerWindow: true}}
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true,
		Open: "harbour/src/use.go", Servers: servers})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	application.viewer.SetMode(viewer.FileView)
	window.Frames(1)
	return application, window
}

// isAt tells whether the viewer shows a file of a project at a line.
func isAt(application *Window, project, path string, line int) bool {
	view := application.viewer
	return view.Project != nil && filepath.Base(view.Project.Path) == project && view.Reference.Path == path && view.MarkedLine == line
}

func TestDefinitionOpensTheDeclaration(test *testing.T) {
	application, window := followingNames(test)
	application.viewer.PlaceCaret(viewer.Place{Line: 3, Column: 20}) // in "Keeper" of lamp.Keeper{}
	press(window, input.KeyF12)
	if !isAt(application, "lighthouse", "src/keeper.go", 4) {
		test.Fatalf("F12 opened %s at line %d, want lighthouse's src/keeper.go at line 4 (%s)",
			application.viewer.Reference.Path, application.viewer.MarkedLine, application.toast.Text())
	}
	if place, _ := application.viewer.Caret(); place != (viewer.Place{Line: 3, Column: 5}) {
		test.Errorf("the caret is at %+v, want on Keeper, at line 3 column 5 from 0", place)
	}
}

func TestBackReturnsToThePlaceBefore(test *testing.T) {
	application, window := followingNames(test)
	application.viewer.PlaceCaret(viewer.Place{Line: 3, Column: 20})
	application.navigator.GoToDefinition(viewer.Place{Line: 3, Column: 20})
	window.Frames(1)
	press(window, input.KeyLeftBracket, input.KeySuper)
	if !isAt(application, "harbour", "src/use.go", 4) {
		test.Fatalf("⌘[ went to %s at line %d, want harbour's src/use.go at line 4",
			application.viewer.Reference.Path, application.viewer.MarkedLine)
	}
	press(window, input.KeyRightBracket, input.KeySuper)
	if !isAt(application, "lighthouse", "src/keeper.go", 4) {
		test.Errorf("⌘] went to %s at line %d, want src/keeper.go again", application.viewer.Reference.Path, application.viewer.MarkedLine)
	}
	press(window, input.KeyLeftBracket, input.KeySuper)
	if !isAt(application, "harbour", "src/use.go", 4) {
		test.Errorf("⌘[ after ⌘] went to %s at line %d, want harbour's src/use.go again", application.viewer.Reference.Path, application.viewer.MarkedLine)
	}
}

func TestACancelledJumpLeavesNoTrail(test *testing.T) {
	application, window := followingNames(test)
	application.viewer.PlaceCaret(viewer.Place{Line: 2, Column: 2})
	typeText(window, "x") // an edit not saved, in the comment: going to another file asks first
	application.navigator.GoToDefinition(keeperUse)
	window.Frames(1)
	if !application.edits.unsaved.Open || application.viewer.GoToColumn != 0 {
		test.Errorf("while asking, the column %d is set (asking %t)", application.viewer.GoToColumn, application.edits.unsaved.Open)
	}
}

// keeperUse is "Keeper" in harbour's line var keeper = lamp.Keeper{}.
var keeperUse = viewer.Place{Line: 3, Column: 20}

func TestReferencesAreListed(test *testing.T) {
	application, window := followingNames(test)
	application.viewer.PlaceCaret(keeperUse)
	press(window, input.KeyF12, input.KeyShift)
	found := application.finder
	if !found.Open || found.Scope != finder.ReferencesScope || found.Name != "uses of Keeper" || len(found.Hits) != 3 {
		test.Fatalf("⇧F12 listed %d uses of %q (open %t), want the 3 of Keeper", len(found.Hits), found.Name, found.Open)
	}
	typeText(window, "harbour")
	if len(application.finder.Hits) != 1 {
		test.Fatalf("typing harbour kept %d uses, want 1", len(application.finder.Hits))
	}
	press(window, input.KeyEnter)
	if !isAt(application, "harbour", "src/use.go", 4) {
		test.Errorf("Enter opened %s at line %d, want harbour's src/use.go at line 4",
			application.viewer.Reference.Path, application.viewer.MarkedLine)
	}
}

func TestHoverShowsTheServersText(test *testing.T) {
	application, window := followingNames(test)
	window.MoveTo(application.viewer.PointOf(keeperUse))
	window.Frames(3)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "Keeper from the fake server") {
		test.Fatalf("resting on Keeper shows no card: %q", application.navigator.Card().Text)
	}
	window.MoveTo(application.viewer.PointOf(viewer.Place{Line: 0, Column: 2}))
	window.Frames(3)
	if shown := strings.Join(window.Texts(), " "); strings.Contains(shown, "Keeper from the fake server") {
		test.Error("the card stays after the pointer left Keeper")
	}
}

func TestCommandClickGoesToTheDeclaration(test *testing.T) {
	application, window := followingNames(test)
	x, y := application.viewer.PointOf(keeperUse)
	window.HoldKey(input.KeySuper)
	window.ClickAt(x, y)
	window.ReleaseKey(input.KeySuper)
	window.Frames(2)
	if !isAt(application, "lighthouse", "src/keeper.go", 4) {
		test.Errorf("⌘-click opened %s at line %d, want lighthouse's src/keeper.go at line 4",
			application.viewer.Reference.Path, application.viewer.MarkedLine)
	}
}

func TestCommandBOnADeclarationListsItsUses(test *testing.T) {
	application, window := followingNames(test)
	application.viewer.PlaceCaret(keeperUse)
	press(window, input.KeyB, input.KeySuper)
	if !isAt(application, "lighthouse", "src/keeper.go", 4) {
		test.Fatalf("⌘B on a use opened %s at line %d, want its declaration", application.viewer.Reference.Path, application.viewer.MarkedLine)
	}
	press(window, input.KeyB, input.KeySuper) // the caret is on Keeper's declaration now
	found := application.finder
	if !found.Open || found.Name != "uses of Keeper" || len(found.Hits) != 3 {
		test.Errorf("⌘B on the declaration listed %d uses of %q (open %t), want the 3 of Keeper", len(found.Hits), found.Name, found.Open)
	}
}

func TestOptionF7ListsTheUses(test *testing.T) {
	application, window := followingNames(test)
	application.viewer.PlaceCaret(keeperUse)
	press(window, input.KeyF7, input.KeyAlt)
	if found := application.finder; !found.Open || found.Name != "uses of Keeper" {
		test.Errorf("⌥F7 listed the uses of %q (open %t), want Keeper's", found.Name, found.Open)
	}
}
