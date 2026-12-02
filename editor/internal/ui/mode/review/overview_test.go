package review

import (
	"fmt"
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// overviewWindow is a window of projects for the review mode, none of them hidden.
type overviewWindow struct{ changed []workspace.FileReference }

func (fake *overviewWindow) Reveal(workspace.FileReference)          {}
func (fake *overviewWindow) RevealLine(workspace.FileReference, int) {}
func (fake *overviewWindow) Target() (workspace.FileReference, bool, bool) {
	return workspace.FileReference{}, false, false
}
func (fake *overviewWindow) OwnBinding(id string) shortcut.Binding {
	return shortcut.Binding{Action: action.Action{ID: id, Description: id}}
}
func (fake *overviewWindow) Hidden(*project.Project) bool            { return false }
func (fake *overviewWindow) ShowEveryProject()                       {}
func (fake *overviewWindow) Shows(workspace.FileReference) bool      { return true }
func (fake *overviewWindow) Searchable(int) bool                     { return true }
func (fake *overviewWindow) ChangedFiles() []workspace.FileReference { return fake.changed }
func (fake *overviewWindow) Relist()                                 {}

// changedProjects is the review mode over count projects, each with files changed files that add
// and remove lines, none viewed yet.
func changedProjects(count, files int) *Mode {
	fake := &overviewWindow{}
	opened := workspace.New("", true)
	for index := range count {
		changed := &project.Project{Name: fmt.Sprint("harbour-", index), Path: fmt.Sprint("/harbour-", index), Branch: "lamps",
			Base: "main", Ahead: 3, Counts: map[string]versioncontrol.LineCounts{}, Fingerprints: map[string]string{}}
		for file := range files {
			path := fmt.Sprint("src/lamp-", file, ".go")
			changed.Changes = append(changed.Changes, versioncontrol.Change{Status: versioncontrol.Modified, Path: path, OldPath: path})
			changed.Counts[path] = versioncontrol.LineCounts{Added: 10, Removed: 2}
			changed.Fingerprints[path] = path
			fake.changed = append(fake.changed, workspace.FileReference{Project: index, Path: path})
		}
		opened.Projects = append(opened.Projects, changed)
	}
	appearance := theme.NewAppearance(nil, theme.BuiltIn()[0].Name, true, nil, "", nil)
	review := New("")
	review.Start(fake, pane.Models{Workspace: &opened, Work: work.New(true, func() {}), Appearance: &appearance,
		Keys: &frame.Keys{}, Toast: &pane.Toast{}, Projects: fake, Keyboard: &pane.Keyboard{}})
	return review
}

// overviewOf is a window that draws the review mode's overview, as the window does while no file is open.
func overviewOf(test testing.TB, review *Mode) *uitest.Window {
	test.Helper()
	window, err := uitest.New(func(context *ui.Context) { review.BuildInsteadOfAFile(context) }, uitest.Size(1200, 800))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(3)
	return window
}

// The overview's words are kept between frames, so they must follow a file marked, and a project
// read again.
func TestTheOverviewCountsAgainWhenAFileIsMarkedOrAProjectReadAgain(test *testing.T) {
	review := changedProjects(2, 3)
	window := overviewOf(test, review)
	if !slices.Contains(window.Texts(), "6 changed files in 2 projects · 0 viewed") {
		test.Fatalf("the overview says %q", window.Texts())
	}
	projects := review.models.Workspace.Projects
	if err := review.reviewed.SetViewed(projects[1], "src/lamp-0.go", true); err != nil {
		test.Fatal(err)
	}
	window.Frame()
	texts := window.Texts()
	if !slices.Contains(texts, "6 changed files in 2 projects · 1 viewed") || !slices.Contains(texts, "1/3") {
		test.Errorf("after a file was marked the overview says %q", texts)
	}
	readAgain := *projects[0]
	readAgain.Changes = readAgain.Changes[:1]
	projects[0] = &readAgain
	window.Frame()
	if texts := window.Texts(); !slices.Contains(texts, "4 changed files in 2 projects · 1 viewed") || !slices.Contains(texts, "1 files") {
		test.Errorf("after a project was read again with one change the overview says %q", texts)
	}
}

// idleOverviewAllocations is the most an idle frame of the overview of 20 projects allocates. All
// are Go UI's screen reader's: the rows' words and bars are made when their project or the marks
// change, not in a frame.
const idleOverviewAllocations = 88

func TestAnIdleFrameOfTheOverviewMakesNoWordsAgain(test *testing.T) {
	window := overviewOf(test, changedProjects(20, 50))
	if allocations := testing.AllocsPerRun(20, window.Frame); allocations > idleOverviewAllocations {
		test.Errorf("an idle frame of the overview allocates %v times, more than %d", allocations, idleOverviewAllocations)
	}
}

// BenchmarkAnIdleFrameOfTheReviewOverview is a frame of the overview of 20 projects of 50 changed
// files each, while no file is open and nothing moves.
func BenchmarkAnIdleFrameOfTheReviewOverview(bench *testing.B) {
	window := overviewOf(bench, changedProjects(20, 50))
	bench.ReportAllocs()
	for bench.Loop() {
		window.Frame()
	}
}
