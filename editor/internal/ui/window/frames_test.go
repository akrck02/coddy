package window

import (
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-ui/uitest"
)

// The benchmarks of whole frames: what a frame costs, in time and allocations, when nothing
// happens and while the file scrolls, in each of the reader's own modes. Run them with
//
//	go test ./editor/internal/ui/window -run '^$' -bench Frame -benchmem
//
// A pane's own benchmark can build on benchmarkFrames with the reader it needs.

// benchmarkFrames measures one frame after step, once what the reader started with has settled.
func benchmarkFrames(bench *testing.B, application *Window, window *uitest.Window, step func()) {
	bench.Helper()
	window.Frames(3)
	bench.ReportAllocs()
	bench.ResetTimer()
	for bench.Loop() {
		step()
		window.Frames(1)
	}
}

// readerOfTides opens a workspace whose development changed a long text file, in a mode, with
// that file open.
func readerOfTides(bench *testing.B, mode string) (*Window, *uitest.Window) {
	folder := makeRepository(bench)
	addLongRepository(bench, folder)
	application := newReader(Settings{Folders: []string{folder}, Synchronous: true, WorkingTree: true,
		Open: "tides/coast.txt", Mode: mode})
	return application, newWindow(bench, application)
}

// readerOfLongUses is the reader of uses showing its file whole, its uses marked, made long
// enough to scroll: the list of uses folds a file to a few rows around them. The lines are added
// after its uses, which stay where they were.
func readerOfLongUses(bench *testing.B) (*Window, *uitest.Window) {
	application, window := readerOfUses(bench)
	application.viewer.SetMode(viewer.FileView)
	window.Frames(1)
	application.viewer.Apply(func(buffer *text.Buffer) {
		buffer.Place(buffer.End(), false)
		buffer.Insert(strings.Repeat("\n// a line of a long file", longFileLines))
	})
	window.Frames(1) // the list counts its rows as it is drawn
	return application, window
}

// scrolling scrolls the file a row down, then back up, one row a frame, and fails the benchmark
// when the file does not scroll at all, which would measure an idle frame instead.
func scrolling(bench *testing.B, application *Window) func() {
	direction := 1
	list := &application.viewer.List
	list.ScrollToStart()
	before := list.Offset
	list.ScrollRows(1)
	if list.Offset == before {
		bench.Fatalf("the file open does not scroll: %d rows in %v pixels", list.Count, list.Area.Height)
	}
	return func() {
		direction = -direction
		list.ScrollRows(direction)
	}
}

func BenchmarkIdleFrameOfTheFilesMode(bench *testing.B) {
	application, window := readerOfTides(bench, "Files")
	benchmarkFrames(bench, application, window, func() {})
}

func BenchmarkIdleFrameOfTheReviewMode(bench *testing.B) {
	application, window := readerOfTides(bench, "Review")
	benchmarkFrames(bench, application, window, func() {})
}

func BenchmarkIdleFrameOfTheUsesMode(bench *testing.B) {
	application, window := readerOfLongUses(bench)
	benchmarkFrames(bench, application, window, func() {})
}

func BenchmarkScrollingFrameOfTheFilesMode(bench *testing.B) {
	application, window := readerOfTides(bench, "Files")
	benchmarkFrames(bench, application, window, scrolling(bench, application))
}

func BenchmarkScrollingFrameOfTheReviewMode(bench *testing.B) {
	application, window := readerOfTides(bench, "Review")
	benchmarkFrames(bench, application, window, scrolling(bench, application))
}

func BenchmarkScrollingFrameOfTheUsesMode(bench *testing.B) {
	application, window := readerOfLongUses(bench)
	benchmarkFrames(bench, application, window, scrolling(bench, application))
}
