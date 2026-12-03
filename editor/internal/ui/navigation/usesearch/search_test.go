package usesearch

import (
	"slices"
	"testing"
)

// The note counts only the places a server can answer for, and says which were never asked.
func TestTheProgressCountsThePlacesAServerReadsAndTellsTheOthers(test *testing.T) {
	going := progress{checked: 4, total: 12, left: 30, unchecked: 2, projects: 3}
	if checking := going.checking(); checking != "checking 4 of 10 places in 3 projects" {
		test.Errorf("the check says %q", checking)
	}
	if leftOut := going.leftOut(); !slices.Equal(leftOut, []string{"30 more places not checked", "2 in files no server reads"}) {
		test.Errorf("the places left out say %q", leftOut)
	}
	done := progress{checked: 10, total: 12, unchecked: 2, projects: 3}
	if checking := done.checking(); checking != "" {
		test.Errorf("a check whose places are all answered still says %q", checking)
	}
}
