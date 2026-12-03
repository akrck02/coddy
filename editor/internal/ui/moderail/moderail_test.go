package moderail

import (
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/mode/files"
	"github.com/akrck02/coddy/editor/internal/ui/mode/review"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

func TestTheRailTellsTheModeClicked(test *testing.T) {
	reading, reviewing := files.New(), review.New(filepath.Join(test.TempDir(), "reviewed"))
	modes := []mode.Mode{reading, reviewing}
	var clicked mode.Mode
	window, err := uitest.New(func(context *ui.Context) {
		context.Box(Layout, func() {
			if each, found := BuildButtons(context, theme.BuiltIn()[0].Look, modes, reading); found {
				clicked = each
			}
		})
	}, uitest.Size(400, 400))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	if err := window.Click(reviewing.Description()); err != nil {
		test.Fatal(err)
	}
	window.Frames(1)
	if clicked != reviewing {
		test.Errorf("clicking the review mode's button chose %v", clicked)
	}
}
