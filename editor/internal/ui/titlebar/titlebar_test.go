package titlebar

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// window is a window with no file buttons nor menu items.
type window struct{}

// binding is an action named by its id.
func binding(id string) shortcut.Binding {
	return shortcut.Binding{Action: action.Action{ID: id, Description: id, Icon: "circle"}}
}
func (window) BuildFileButtons(*ui.Context, bool)         {}
func (window) FileButtonsWidth(*ui.Context, bool) float32 { return 0 }
func (window) BuildMenuItems(*ui.Context)                 {}

// models are a workspace of the folders, a theme and actions named by their ids, as the window
// gives the bar.
func models(folders ...string) pane.Models {
	opened := workspace.New("", true)
	opened.Folders = folders
	appearance := theme.NewAppearance(nil, "", true, nil, "", nil)
	return pane.Models{Workspace: &opened, Work: work.New(true, func() {}), Appearance: &appearance, Keys: &frame.Keys{}, Toast: &pane.Toast{},
		Keyboard: &pane.Keyboard{Binding: binding}}
}

func TestTheWorkspaceIsNamedByItsFirstFolderAndHowManyMore(test *testing.T) {
	for _, each := range []struct {
		folders []string
		want    string
	}{
		{nil, "Coddy"},
		{[]string{"/projects/lighthouse"}, "lighthouse"},
		{[]string{"/projects/lighthouse", "/projects/harbour", "/projects/quay"}, "lighthouse and 2 more"},
	} {
		if name := Name(each.folders); name != each.want {
			test.Errorf("%v is named %q, want %q", each.folders, name, each.want)
		}
	}
}

func TestTheMenuTellsWhatWasAskedBesidesItsActions(test *testing.T) {
	bar := New(models("/projects/lighthouse"))
	var asked []Asked
	shown, err := uitest.New(func(context *ui.Context) {
		if each := bar.Build(context, window{}, Facts{Width: 1000}); each != NothingAsked {
			asked = append(asked, each)
		}
	}, uitest.Size(1000, 600))
	if err != nil {
		test.Fatal(err)
	}
	shown.Frames(2)
	if !slices.Contains(shown.Texts(), "lighthouse") {
		test.Errorf("the bar does not name the workspace: %v", shown.Texts())
	}
	for _, item := range []string{"Hide git status", "Close all projects"} {
		if err := shown.Click(MenuName); err != nil {
			test.Fatal(err)
		}
		shown.Frames(2)
		if err := shown.Click(item); err != nil {
			test.Fatal(err)
		}
		shown.Frames(2)
	}
	if !slices.Equal(asked, []Asked{ToggleStatus, CloseAll}) {
		test.Errorf("the menu asked %v, want the status toggled then every project closed", asked)
	}
}
