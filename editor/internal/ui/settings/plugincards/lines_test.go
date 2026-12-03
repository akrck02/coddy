package plugincards

import "testing"

// letters measures a text as a letter a pixel, for lines whose breaks are easy to follow.
func letters(text string) float32 { return float32(len([]rune(text))) }

func TestADescriptionTakesTwoLinesAtMost(test *testing.T) {
	cases := []struct {
		text, first, second string
	}{
		{"Reads Go.", "Reads Go.", ""},
		{"Reads Go with gopls today", "Reads Go with", "gopls today"},
		{"Reads Go with gopls, then finds every use of a name", "Reads Go with", "gopls, then…"},
		{"Unbreakablewordlongerthanaline and more", "Unbreakablewordlongerthanaline", "and more"},
	}
	for _, each := range cases {
		first, second := splitInTwoLines(each.text, 14, letters)
		if first != each.first || second != each.second {
			test.Errorf("%q breaks into %q and %q, want %q and %q", each.text, first, second, each.first, each.second)
		}
	}
}
