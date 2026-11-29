package window

import (
	"errors"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
)

// Whatever asks for actions by name (a command line, a language model's tool) gets what the keys do.
func TestAnActionAskedForByItsNameDoesWhatItsKeyDoes(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go", ReadOnly: true})
	window := newWindow(test, application)
	window.Frames(2)
	if err := action.Run(application, "toggle-sidebar"); err != nil {
		test.Fatal(err)
	}
	if !application.Preferences().SidebarFolded || application.focus != viewerPane {
		test.Error("toggle-sidebar, asked for by its name, did not fold the sidebar as ⌘⇧E does")
	}
	if err := action.Run(application, "read-only"); err != nil || application.settings.ReadOnly {
		test.Errorf("read-only, asked for by its name, gave %v and left the files read-only", err)
	}
	if err := action.Run(application, "fold-the-moon"); !errors.Is(err, action.Unknown) {
		test.Errorf("a name no action has gave %v", err)
	}
}
