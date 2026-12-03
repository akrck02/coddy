package linewrap

import (
	"testing"

	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// paragraphWindow is a window as wide as width that draws text as a paragraph.
func paragraphWindow(test *testing.T, text string, width float32) *uitest.Window {
	test.Helper()
	window, err := uitest.New(func(context *ui.Context) {
		context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow()}, func() {
			Paragraph(context, text, ui.TextStyle{})
		})
	}, uitest.Size(width, 400))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	return window
}

func TestAParagraphGoesOnBelowWhenItsWordsDoNotFitOneLine(test *testing.T) {
	window := paragraphWindow(test, "lighthouse harbour quay", 120)
	first, err := window.Element("lighthouse")
	if err != nil {
		test.Fatal(err)
	}
	last, err := window.Element("quay")
	if err != nil {
		test.Fatal(err)
	}
	if last.Rect.Y <= first.Rect.Y {
		test.Errorf("the last word is at %v, not below the first at %v", last.Rect.Y, first.Rect.Y)
	}
}

func TestAParagraphThatFitsStaysOnOneLine(test *testing.T) {
	window := paragraphWindow(test, "lighthouse harbour quay", 1000)
	first, _ := window.Element("lighthouse")
	last, _ := window.Element("quay")
	if last.Rect.Y != first.Rect.Y || last.Rect.X <= first.Rect.X {
		test.Errorf("the words are at %v and %v, want one line", first.Rect, last.Rect)
	}
}
