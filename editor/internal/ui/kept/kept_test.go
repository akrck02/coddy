package kept

import (
	"strconv"
	"testing"
)

func TestWordsAreWrittenAgainOnlyWhenTheirValueChanges(test *testing.T) {
	var words Value[int, string]
	writes := 0
	count := func(value int) string { writes++; return strconv.Itoa(value) + " files" }
	for range 3 {
		if got := words.Of(2, count); got != "2 files" {
			test.Fatalf("the words for 2 are %q", got)
		}
	}
	if got := words.Of(3, count); got != "3 files" || writes != 2 {
		test.Errorf("after 2 three times and 3 once: %q, written %d times, want 2", got, writes)
	}
}
