package diff

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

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
