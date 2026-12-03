package notes

import (
	"strconv"
	"testing"
)

func TestACardStartsUnderThePointerAndKeepsInsideTheWindow(test *testing.T) {
	if left, top := placeCard(100, 100, 300, 200, 1000, 800); left != 108 || top != 120 {
		test.Errorf("with room the card starts at %v, %v, want 108, 120", left, top)
	}
	if left, _ := placeCard(900, 100, 300, 200, 1000, 800); left != 692 {
		test.Errorf("near the right edge the card starts at %v, want 692", left)
	}
	if _, top := placeCard(100, 700, 300, 200, 1000, 800); top != 492 {
		test.Errorf("with no room under the pointer the card starts at %v, want 492 above it", top)
	}
}

func TestALongCardEndsInAnEllipsis(test *testing.T) {
	var lines []string
	for index := range hoverLineLimit + 3 {
		lines = append(lines, "line "+strconv.Itoa(index))
	}
	kept := limitLines(lines)
	if len(kept) != hoverLineLimit+1 || kept[hoverLineLimit] != "…" {
		test.Errorf("a card of %d lines keeps %d, ending %q", len(lines), len(kept), kept[len(kept)-1])
	}
	if short := limitLines(lines[:2]); len(short) != 2 {
		test.Errorf("a short card keeps %d lines of 2", len(short))
	}
}
