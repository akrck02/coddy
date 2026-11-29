package diff

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

func unchangedLines(count int) []versioncontrol.DiffLine {
	lines := make([]versioncontrol.DiffLine, count)
	for index := range lines {
		lines[index] = versioncontrol.DiffLine{Kind: versioncontrol.Context, OldNumber: index + 1, NewNumber: index + 1}
	}
	return lines
}

func TestUnchangedLinesFarFromAChangeAreFolded(test *testing.T) {
	diff := unchangedLines(20)
	diff[10].Kind = versioncontrol.Insertion
	rows := Rows(diff, 3, nil)
	// 7 folded, 3 before, the change, 3 after, 6 folded
	if len(rows) != 9 || !rows[0].IsFold() || rows[0].Folded != 7 || !rows[8].IsFold() || rows[8].Folded != 6 {
		test.Fatalf("rows: %+v", rows)
	}
	opened := Rows(diff, 3, map[int]bool{0: true})
	if len(opened) != 15 {
		test.Errorf("opening the first fold shows %d rows, want 15", len(opened))
	}
	if all := Rows(diff, -1, nil); len(all) != 20 {
		test.Errorf("the full view shows %d rows, want 20", len(all))
	}
	if starts := HunkStarts(rows); len(starts) != 1 || starts[0] != 4 {
		test.Errorf("hunks start at %v, want [4]", starts)
	}
}
