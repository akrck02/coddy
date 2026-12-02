package finder

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// fakeWindow is a window of one project that keeps the file it opened; the finder's models are
// real ones, a workspace of that project and a queue that runs its work at once.
type fakeWindow struct {
	models     pane.Models
	candidates []Candidate
	opened     workspace.FileReference
	openedLine int
}

// everyProject is projects all in sight and searched, with no changed files to step through.
type everyProject struct{}

func (everyProject) Hidden(*project.Project) bool            { return false }
func (everyProject) ShowEveryProject()                       {}
func (everyProject) Shows(workspace.FileReference) bool      { return true }
func (everyProject) Searchable(int) bool                     { return true }
func (everyProject) ChangedFiles() []workspace.FileReference { return nil }
func (everyProject) Relist()                                 {}

func (window *fakeWindow) OpenAt(file workspace.FileReference, line int) {
	window.opened, window.openedLine = file, line
}

// newFakeWindow is a window over one git repository that holds lamp.go.
func newFakeWindow(test *testing.T) *fakeWindow {
	folder := test.TempDir()
	lines := "package lamp\n\n// Keeper keeps the light\nfunc Keeper() {}\n"
	if err := os.WriteFile(filepath.Join(folder, "lamp.go"), []byte(lines), 0o644); err != nil {
		test.Fatal(err)
	}
	for _, arguments := range [][]string{{"init", "-q"}, {"add", "."}} {
		command := exec.Command("git", arguments...)
		command.Dir = folder
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v %s", arguments, err, output)
		}
	}
	opened := workspace.New("", true)
	opened.Projects = []*project.Project{{Name: "lighthouse", Path: folder, Control: git.Control}}
	appearance := theme.NewAppearance(nil, "", true, nil, "", nil)
	return &fakeWindow{
		models: pane.Models{Workspace: &opened, Work: work.New(true, func() {}), Appearance: &appearance, Keys: &frame.Keys{}, Toast: &pane.Toast{}, Projects: everyProject{}},
		candidates: []Candidate{
			{Project: 0, Path: "lamp.go", Label: "lighthouse/lamp.go"},
			{Project: 0, Path: "tower.md", Label: "lighthouse/tower.md"},
		},
	}
}

func TestTheNamesSourceFindsAFileByPartOfItsNameAndOpensItAtItsTop(test *testing.T) {
	window := newFakeWindow(test)
	finder := New(window.models, &window.candidates)
	finder.Show(NamesScope)
	finder.Query = "lamp"
	finder.refresh(window)
	if finder.count() != 1 {
		test.Fatalf("%d files match \"lamp\", want 1", finder.count())
	}
	finder.choose(window)
	if window.opened.Path != "lamp.go" || window.openedLine != 0 {
		test.Errorf("opened %v at line %d, want lamp.go at its top", window.opened, window.openedLine)
	}
}

func TestTheContentSourceFindsTheLinesThatHoldTheTextAndOpensOneAtItsLine(test *testing.T) {
	window := newFakeWindow(test)
	finder := New(window.models, &window.candidates)
	finder.Show(ContentScope)
	finder.Query = "Keeper"
	finder.refresh(window)
	if finder.count() != 2 {
		test.Fatalf("%d lines hold \"Keeper\", want 2", finder.count())
	}
	finder.choose(window)
	if window.opened.Path != "lamp.go" || window.openedLine != 3 {
		test.Errorf("opened %v at line %d, want lamp.go at line 3", window.opened, window.openedLine)
	}
}

func TestTheContentSourceWaitsForTwoLetters(test *testing.T) {
	window := newFakeWindow(test)
	finder := New(window.models, &window.candidates)
	finder.Show(ContentScope)
	finder.Query = "K"
	finder.refresh(window)
	if finder.count() != 0 {
		test.Errorf("one letter found %d lines, want none", finder.count())
	}
}

func TestTheReferencesSourceNarrowsTheUsesByFileOrLine(test *testing.T) {
	window := newFakeWindow(test)
	finder := New(window.models, &window.candidates)
	finder.ShowUses(window, "uses of Keeper", []Use{
		{Project: 0, Path: "lamp.go", Line: 4, Column: 5, Length: 6, Text: "func Keeper() {}"},
		{Project: 0, Path: "tower.go", Line: 9, Column: 1, Length: 6, Text: "Keeper()"},
	})
	finder.refresh(window)
	if finder.count() != 2 {
		test.Fatalf("%d uses listed, want 2", finder.count())
	}
	finder.Query = "tower"
	finder.refresh(window)
	if finder.count() != 1 {
		test.Fatalf("%d uses hold \"tower\", want 1", finder.count())
	}
	finder.choose(window)
	if window.opened.Path != "tower.go" || window.openedLine != 9 {
		test.Errorf("opened %v at line %d, want tower.go at line 9", window.opened, window.openedLine)
	}
}
