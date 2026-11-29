package viewer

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
	rows := DiffRows(diff, 3, nil)
	// 7 folded, 3 before, the change, 3 after, 6 folded
	if len(rows) != 9 || !rows[0].IsFold() || rows[0].Folded != 7 || !rows[8].IsFold() || rows[8].Folded != 6 {
		test.Fatalf("rows: %+v", rows)
	}
	opened := DiffRows(diff, 3, map[int]bool{0: true})
	if len(opened) != 15 {
		test.Errorf("opening the first fold shows %d rows, want 15", len(opened))
	}
	if all := DiffRows(diff, -1, nil); len(all) != 20 {
		test.Errorf("the full view shows %d rows, want 20", len(all))
	}
	if starts := HunkStarts(rows); len(starts) != 1 || starts[0] != 4 {
		test.Errorf("hunks start at %v, want [4]", starts)
	}
}

func TestTheChangedWordsOfAReplacedLineAreFound(test *testing.T) {
	rows := []Row{
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Removal, OldNumber: 1}},
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Insertion, NewNumber: 1}},
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Removal, OldNumber: 2}},
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Insertion, NewNumber: 2}},
	}
	texts := map[versioncontrol.DiffLine]string{
		rows[0].Line: `version = "1.5.26"`, rows[1].Line: `version = "1.5.27"`,
		rows[2].Line: `alpha`, rows[3].Line: `something else entirely`,
	}
	spans := InlineChanges(rows, func(line versioncontrol.DiffLine) []rune { return []rune(texts[line]) })
	if spans[0] != (Span{16, 17}) || spans[1] != (Span{16, 17}) {
		test.Errorf("the version's changed digit is at %+v and %+v, want 16–17", spans[0], spans[1])
	}
	if _, marked := spans[3]; marked {
		test.Errorf("a line replaced wholly has a changed part marked: %+v", spans[3])
	}
}

func TestTheGutterMarksAddedChangedAndRemovedLines(test *testing.T) {
	diff := []versioncontrol.DiffLine{
		{Kind: versioncontrol.Context, OldNumber: 1, NewNumber: 1},
		{Kind: versioncontrol.Removal, OldNumber: 2},
		{Kind: versioncontrol.Insertion, NewNumber: 2},
		{Kind: versioncontrol.Insertion, NewNumber: 3},
		{Kind: versioncontrol.Context, OldNumber: 3, NewNumber: 4},
		{Kind: versioncontrol.Removal, OldNumber: 4},
		{Kind: versioncontrol.Context, OldNumber: 5, NewNumber: 5},
		{Kind: versioncontrol.Insertion, NewNumber: 6},
		{Kind: versioncontrol.Removal, OldNumber: 6},
	}
	marks := LineMarks(diff)
	want := map[int]Mark{2: ModifiedMark, 3: ModifiedMark, 5: RemovedAbove, 6: AddedMark}
	for number, mark := range want {
		if marks[number] != mark {
			test.Errorf("line %d is marked %d, want %d", number, marks[number], mark)
		}
	}
}
