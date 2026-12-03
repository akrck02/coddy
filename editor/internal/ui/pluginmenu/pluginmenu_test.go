package pluginmenu

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/coddy/sdk"
)

// The viewer shows one note a line: comments on the same line join, in the order given, and those
// not on a line of the file wait.
func TestCommentsOnOneLineJoinAndThoseOnNoLineWait(test *testing.T) {
	words := commentWords([]sdk.ReviewComment{
		{File: "src/lamp.go", Line: 4, Author: "keeper", Text: "always on?"},
		{File: "src/lamp.go", Line: 4, Author: "sailor", Text: "yes"},
		{File: "src/lamp.go", Line: 0, Author: "keeper", Text: "on the whole file"},
		{File: "notes.txt", Line: 1, Author: "sailor", Text: "typo"},
	})
	if said := words["src/lamp.go"][4]; said != "keeper: always on?  ·  sailor: yes" {
		test.Errorf("line 4 says %q", said)
	}
	if len(words["src/lamp.go"]) != 1 || words["notes.txt"][1] != "sailor: typo" {
		test.Errorf("the comments are %v", words)
	}
}

func TestAPullRequestIsListedByNumberTitleAuthorAndBase(test *testing.T) {
	labels := reviewLabels([]sdk.Review{{ID: "12", Title: "Brighter lamp", Author: "keeper", BaseRef: "main"}})
	if !slices.Equal(labels, []string{"#12  Brighter lamp · keeper (main)"}) {
		test.Errorf("the pull request is listed as %q", labels)
	}
}

// nothingShown is a window that shows no project.
type nothingShown struct{}

func (nothingShown) ShownProject() *project.Project { return nil }
func (nothingShown) ShowReview(path string)         {}

func TestWithNoProjectShownThePullRequestsAreOfTheFirstProject(test *testing.T) {
	space := workspace.New("", false)
	space.Projects = []*project.Project{{Name: "harbour", Path: "/harbour"}, {Name: "quay", Path: "/quay"}}
	view := viewer.New(pane.Models{Workspace: &space})
	menu := New(pane.Models{Workspace: &space}, nothingShown{}, &view, nil)
	if reviewed := menu.reviewedProject(); reviewed == nil || reviewed.Name != "harbour" {
		test.Errorf("with nothing shown the pull requests are of %+v, want harbour's", reviewed)
	}
	space.Projects = nil
	if reviewed := menu.reviewedProject(); reviewed != nil {
		test.Errorf("with no project open the pull requests are of %+v, want none", reviewed)
	}
}
