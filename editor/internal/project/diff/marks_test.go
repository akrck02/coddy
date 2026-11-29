package diff

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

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
