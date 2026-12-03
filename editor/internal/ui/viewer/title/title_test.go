package title

import (
	"slices"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// width is a text's width at 7 pixels a letter.
func width(text string) float32 { return float32(len([]rune(text))) * 7 }

func TestThePathIsABreadcrumbOfItsFoldersNearestTheFileFirst(test *testing.T) {
	folder := "common/src/main/java/org/harbour/lamp/common/data/repository"
	all := crumbs(folder, width, 2000)
	if !slices.Equal(all, []string{"common", "src", "main", "java", "org", "harbour", "lamp", "common", "data", "repository"}) {
		test.Errorf("with room for all: %v", all)
	}
	// room for "…", "data" and "repository", and three crumbs' padding, chevrons and gaps
	room := width("…") + width("data") + width("repository") + 3*crumbWidth
	some := crumbs(folder, width, room)
	if !slices.Equal(some, []string{"…", "data", "repository"}) {
		test.Errorf("with room for the last two: %v", some)
	}
	if none := crumbs(folder, width, 10); !slices.Equal(none, []string{"…"}) {
		test.Errorf("with no room: %v", none)
	}
	if top := crumbs("", width, 500); len(top) != 0 {
		test.Errorf("a file at the top of its project has crumbs: %v", top)
	}
}

func TestTheSavedMarkShowsAMomentAndFades(test *testing.T) {
	cases := []struct {
		elapsed time.Duration
		want    float32
	}{
		{0, 1},
		{savedMarkTime - savedMarkFade, 1},
		{savedMarkTime - savedMarkFade/2, 0.5},
		{savedMarkTime, 0},
		{time.Hour, 0},
	}
	for _, each := range cases {
		if shown := savedMarkAt(each.elapsed); shown != each.want {
			test.Errorf("%v after a save the mark shows %v, want %v", each.elapsed, shown, each.want)
		}
	}
}

func TestTheProjectIsNamedFromTheWorkspaceAndNamelessOnceGone(test *testing.T) {
	open := &workspace.Workspace{Projects: []*project.Project{{Name: "harbour"}}}
	title := New(pane.Models{Workspace: open})
	if name := title.projectName(workspace.FileReference{Project: 0}); name != "harbour" {
		test.Errorf("the project is named %q", name)
	}
	if name := title.projectName(workspace.FileReference{Project: 1}); name != "" {
		test.Errorf("a project no longer open is named %q", name)
	}
}
