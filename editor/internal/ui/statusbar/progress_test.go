package statusbar

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// The bar of a mode's progress fills as far as the work has gone in each frame, and turns
// positive once it is all done, though it keeps one painting from frame to frame.
func TestTheProgressBarFollowsEachChangeOfProgress(test *testing.T) {
	appearance := theme.NewAppearance(nil, "", false, nil, "", func(error) {})
	var bar Bar
	facts := Facts{Progress: Progress{Done: 1, Total: 4, Words: "1 of 4 viewed"}}
	build := func(context *ui.Context) {
		bar.Build(context, appearance.Look(), facts, func(*ui.Context) {})
	}
	window, err := uitest.New(build, uitest.Size(900, 100))
	if err != nil {
		test.Fatal(err)
	}
	for _, step := range []struct{ done, total int }{{1, 4}, {3, 4}, {0, 4}, {4, 4}, {2, 8}} {
		facts.Progress = Progress{Done: step.done, Total: step.total, Words: "viewed"}
		window.Frames(1)
		track, filled := progressDrawn(window.DrawList())
		if track.Area.Width == 0 {
			test.Fatalf("at %d of %d no bar is drawn", step.done, step.total)
		}
		want := track.Area.Width * float32(step.done) / float32(step.total)
		if filled.Area.Width != want {
			test.Errorf("at %d of %d the bar is filled %v of %v, want %v", step.done, step.total, filled.Area.Width, track.Area.Width, want)
		}
		if done := step.done == step.total; step.done > 0 && (filled.Fill == window.Context().Theme.Positive) != done {
			test.Errorf("at %d of %d the bar is %v", step.done, step.total, filled.Fill)
		}
	}
}

// progressDrawn is the progress bar's track and the part of it filled, the rectangles of its height.
func progressDrawn(drawing *draw2d.List) (track, filled draw2d.Command) {
	var found []draw2d.Command
	for _, command := range drawing.Commands {
		if command.Kind == draw2d.RectangleKind && command.Area.Height == 4 {
			found = append(found, command)
		}
	}
	if len(found) > 0 {
		track = found[0]
	}
	if len(found) > 1 {
		filled = found[1]
	}
	return track, filled
}
