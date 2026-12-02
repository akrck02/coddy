package window

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

func TestTheNextChangedFileGoesRoundAndSkipsWhatIsLeftOut(test *testing.T) {
	first := workspace.FileReference{Path: "a.go"}
	left := workspace.FileReference{Path: "b.go"}
	last := workspace.FileReference{Path: "c.go"}
	files := listing{changed: []workspace.FileReference{first, left, last}}
	kept := func(reference workspace.FileReference) bool { return reference != left }
	cases := []struct {
		current workspace.FileReference
		open    bool
		step    int
		want    workspace.FileReference
	}{
		{first, true, 1, last},
		{last, true, 1, first},
		{first, true, -1, last},
		{workspace.FileReference{}, false, 1, first},
		{workspace.FileReference{}, false, -1, last},
	}
	for _, each := range cases {
		if got, found := files.nextChanged(each.current, each.open, each.step, kept); !found || got != each.want {
			test.Errorf("from %q (open %t) by %d gives %q, want %q", each.current.Path, each.open, each.step, got.Path, each.want.Path)
		}
	}
	if _, found := files.nextChanged(first, true, 1, func(workspace.FileReference) bool { return false }); found {
		test.Error("a step with no changed file kept found one")
	}
}

func TestAFileIsFoundByItsLabelOnly(test *testing.T) {
	files := listing{candidates: []finder.Candidate{{Project: 1, Path: "main.go", Label: "tool/main.go"}}}
	if reference, found := files.byLabel("tool/main.go"); !found || reference != (workspace.FileReference{Project: 1, Path: "main.go"}) {
		test.Errorf("the label found %v, %t", reference, found)
	}
	if _, found := files.byLabel("main.go"); found {
		test.Error("a path without its project found a file")
	}
}
