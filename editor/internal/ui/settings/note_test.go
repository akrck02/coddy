package settings

import (
	"testing"

	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// A note that wraps keeps its lines as far apart as its words, a space each way, so a long note
// under a part of the settings reads as the prose around it.
func TestTheLinesOfANoteAreAsFarApartAsItsWords(test *testing.T) {
	build := func(context *ui.Context) {
		context.Box(ui.Layout{Width: ui.Fixed(150)}, func() {
			note(context, "north south east west harbour lantern")
		})
	}
	window, err := uitest.New(build, uitest.Size(400, 300))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	words := map[string]uitest.Element{}
	for _, word := range []string{"north", "south", "east", "west", "harbour", "lantern"} {
		found, err := window.Element(word)
		if err != nil {
			test.Fatal(err)
		}
		words[word] = found
	}
	first, after := words["north"].Rect, words["south"].Rect
	between := after.X - first.Right()
	var below *uitest.Element
	for _, word := range []string{"south", "east", "west", "harbour", "lantern"} {
		if found := words[word]; found.Rect.Y > first.Y {
			below = &found
			break
		}
	}
	if after.Y != first.Y || below == nil {
		test.Fatalf("the note does not wrap after its first two words: %v", words)
	}
	if apart := below.Rect.Y - first.Bottom(); between <= 0 || apart < between-0.5 || apart > between+0.5 {
		test.Errorf("the note's lines are %v apart and its words %v, want the same space", apart, between)
	}
}
