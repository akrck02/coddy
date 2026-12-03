package statusbar

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
)

func TestABranchStandsAgainstItsBaseAndAPlainFolderHasNone(test *testing.T) {
	ahead := &project.Project{Branch: "lantern", Base: "origin/main", Ahead: 2}
	if branch := BranchOf(ahead); branch != (Branch{Name: "lantern", Base: "origin/main", Ahead: 2}) {
		test.Errorf("the branch stands as %+v", branch)
	}
	if branch := BranchOf(&project.Project{Branch: "lantern"}); branch != (Branch{}) {
		test.Errorf("a project with no base stands as %+v", branch)
	}
	if branch := BranchOf(&project.Project{Base: "main", Control: &project.FolderControl{}}); branch != (Branch{}) {
		test.Errorf("a plain folder stands as %+v", branch)
	}
}

func TestAModesProgressIsCountedOnlyWhenCountedAtAnotherTime(test *testing.T) {
	var bar Bar
	counts := 0
	count := func() Progress { counts++; return Progress{Done: counts, Total: 3} }
	first := bar.ProgressOf(Counted{Listings: 1, Mode: "review"}, count)
	again := bar.ProgressOf(Counted{Listings: 1, Mode: "review"}, count)
	if counts != 1 || again != first {
		test.Errorf("asked twice at one time it was counted %d times, and gave %+v then %+v", counts, first, again)
	}
	if relisted := bar.ProgressOf(Counted{Listings: 2, Mode: "review"}, count); counts != 2 || relisted.Done != 2 {
		test.Errorf("listed again it was counted %d times, giving %+v", counts, relisted)
	}
}
