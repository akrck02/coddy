package pane

import (
	"strings"
	"testing"
	"time"

	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// noMeasures measures nothing: the toast's test only asks whether a note shows.
type noMeasures struct{}

func (noMeasures) MeasureText(string, float32, draw2d.Weight, float32) draw2d.TextMetrics {
	return draw2d.TextMetrics{}
}

func (noMeasures) HasIcon(string) bool { return false }

func TestANoteStaysLongEnoughToReadAndThenGoes(test *testing.T) {
	context := ui.NewWithMeasurer(noMeasures{})
	start := time.Now()
	var toast Toast
	toast.Say("No one else uses Quay")
	if !toast.Build(context, start) || !toast.Build(context, start.Add(2*time.Second)) {
		test.Fatal("the note did not show for three seconds")
	}
	if toast.Build(context, start.Add(8*time.Second)) || toast.Text() != "" {
		test.Errorf("the note still shows after eight seconds: %q", toast.Text())
	}
}

func TestANewNoteTakesThePlaceOfTheOneShownAndLastsItsOwnTime(test *testing.T) {
	context := ui.NewWithMeasurer(noMeasures{})
	start := time.Now()
	var toast Toast
	toast.Say("Saved")
	toast.Build(context, start)
	toast.Say("Not saved")
	if !toast.Build(context, start.Add(2*time.Second)) || toast.Text() != "Not saved" {
		test.Fatalf("the window shows %q, want the newer note", toast.Text())
	}
	if !toast.Build(context, start.Add(4*time.Second)) {
		test.Error("the newer note went with the time of the first, not its own")
	}
	long := strings.Repeat("word ", 40)
	toast.Say(long)
	toast.Build(context, start.Add(10*time.Second))
	if !toast.Build(context, start.Add(17*time.Second)) || toast.Build(context, start.Add(18*time.Second)) {
		test.Error("a long note does not stay its longest, eight seconds, and then go")
	}
}
