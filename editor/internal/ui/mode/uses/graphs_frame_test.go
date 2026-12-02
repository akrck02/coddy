package uses

import (
	"testing"

	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// graphWindow is a window that draws the uses of Lamp over the viewer, in a view, as the window
// does in each frame.
func graphWindow(test testing.TB, shown view) *uitest.Window {
	test.Helper()
	uses, _ := lamps()
	uses.view = shown
	window, err := uitest.New(func(context *ui.Context) {
		context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, func() {
			uses.BuildOverViewer(context)
		})
	}, uitest.Size(1200, 800))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(3) // the scene is laid out and the arrows drawn once
	return window
}

// idleGraphAllocations is the most an idle frame of either graph allocates. All are Go UI's
// screen reader's: the scene, its caption and the canvas's painter are made when what they show
// changes, not in a frame.
const idleGraphAllocations = 7

func TestAnIdleFrameOfAGraphMakesNothingThatOnlyChangesWithData(test *testing.T) {
	for _, shown := range []view{nameView, projectsView} {
		window := graphWindow(test, shown)
		if allocations := testing.AllocsPerRun(20, window.Frame); allocations > idleGraphAllocations {
			test.Errorf("an idle frame of %s allocates %v times, more than %d", viewNames[shown], allocations, idleGraphAllocations)
		}
	}
}

// BenchmarkAnIdleFrameOfTheNameGraph is a frame of the graph of who uses the name, nothing moving.
func BenchmarkAnIdleFrameOfTheNameGraph(bench *testing.B) {
	window := graphWindow(bench, nameView)
	bench.ReportAllocs()
	for bench.Loop() {
		window.Frame()
	}
}

// BenchmarkAnIdleFrameOfTheProjectsGraph is a frame of the graph of the repositories, nothing moving.
func BenchmarkAnIdleFrameOfTheProjectsGraph(bench *testing.B) {
	window := graphWindow(bench, projectsView)
	bench.ReportAllocs()
	for bench.Loop() {
		window.Frame()
	}
}
