package viewer

import (
	"fmt"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// bigFileLines is how long the file of the frame benchmarks is: longer than most code, so a cost
// that grows with the file shows; every changedEvery-th line of it was replaced.
const (
	bigFileLines = 10000
	changedEvery = 50
)

// scrollRowsPerFrame is how far each frame of a scrolling benchmark moves, as a fast wheel does.
const scrollRowsPerFrame = 3

// noWindow is a window that is never asked anything while a file is open.
type noWindow struct{}

func (noWindow) OpenFolder() {}

// fileText is a Go file of a number of lines, each of a few coloured pieces.
func fileText(count int) string {
	var text strings.Builder
	for number := 1; number <= count; number++ {
		fmt.Fprintf(&text, "\tbeam := lamp.Light(%d) // keeps the harbour lit\n", number)
	}
	return text.String()
}

// changedFileOf is a file of a number of lines of code, every changedEvery-th of them replaced.
func changedFileOf(count int) *document.Document {
	text := fileText(count)
	coloured := highlight.Lines("lamp.go", text)
	var changes []versioncontrol.DiffLine
	for number := 1; number <= count; number++ {
		if number%changedEvery == 0 {
			changes = append(changes, versioncontrol.DiffLine{Kind: versioncontrol.Removal, OldNumber: number},
				versioncontrol.DiffLine{Kind: versioncontrol.Insertion, NewNumber: number})
			continue
		}
		changes = append(changes, versioncontrol.DiffLine{Kind: versioncontrol.Context, OldNumber: number, NewNumber: number})
	}
	return &document.Document{Path: "lighthouse/lamp.go", Text: text, Changed: true,
		Change:   versioncontrol.Change{Path: "lighthouse/lamp.go", OldPath: "lighthouse/lamp.go", Status: versioncontrol.Modified},
		OldLines: coloured, NewLines: coloured, Diff: changes}
}

// viewing is a test window of 1200 by 800 pixels showing a file of a number of lines in a mode, its
// frames building the view alone.
func viewing(test testing.TB, count int, mode Mode) (*Viewer, *uitest.Window) {
	test.Helper()
	opened := workspace.New("", true)
	appearance := theme.NewAppearance(nil, "", true, nil, "", nil)
	view := New(pane.Models{Workspace: &opened, Appearance: &appearance, Keys: &frame.Keys{},
		Keyboard: &pane.Keyboard{Covered: func() bool { return false }, ReadOnly: true}})
	view.Start(workspace.FileReference{Path: "lighthouse/lamp.go"}, &project.Project{Name: "lighthouse"})
	view.Show(changedFileOf(count), mode == DiffView)
	view.SetMode(mode)
	window, err := uitest.New(func(context *ui.Context) { view.Build(context, noWindow{}) }, uitest.Size(1200, 800))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	return &view, window
}

// benchmarkFrames runs a frame per iteration, moving the view as move says first.
func benchmarkFrames(bench *testing.B, view *Viewer, window *uitest.Window, move func(view *Viewer)) {
	bench.ReportAllocs()
	bench.ResetTimer()
	for range bench.N {
		move(view)
		window.Frame()
	}
}

// still leaves the view where it is.
func still(*Viewer) {}

// scrolling moves the view a few rows down each frame, back to the top past the end.
func scrolling(view *Viewer) {
	view.List.Offset += scrollRowsPerFrame * codeRowHeight
	if view.List.Offset > float32(view.RowCount())*codeRowHeight {
		view.List.Offset = 0
	}
}

func BenchmarkAnIdleFrameOfABigFile(bench *testing.B) {
	view, window := viewing(bench, bigFileLines, FileView)
	benchmarkFrames(bench, view, window, still)
}

func BenchmarkScrollingABigFile(bench *testing.B) {
	view, window := viewing(bench, bigFileLines, FileView)
	benchmarkFrames(bench, view, window, scrolling)
}

func BenchmarkScrollingTheChangesOfABigFile(bench *testing.B) {
	view, window := viewing(bench, bigFileLines, DiffView)
	benchmarkFrames(bench, view, window, scrolling)
}

// smallFileLines is how long the file is that a big one's frames are compared with.
const smallFileLines = 5

func TestAFrameOfABigFileAllocatesNoMoreThanOneOfASmallFile(test *testing.T) {
	for _, mode := range []Mode{FileView, DiffView} {
		_, small := viewing(test, smallFileLines, mode)
		_, big := viewing(test, bigFileLines, mode)
		smallAllocations := testing.AllocsPerRun(20, small.Frame)
		if bigAllocations := testing.AllocsPerRun(20, big.Frame); bigAllocations > smallAllocations {
			test.Errorf("in mode %d a frame of %d lines allocates %v times, one of %d lines %v",
				mode, bigFileLines, bigAllocations, smallFileLines, smallAllocations)
		}
	}
}
