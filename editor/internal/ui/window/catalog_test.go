package window

import (
	"errors"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
)

// An action asked for by its name does what its key does: whatever comes to ask for actions by
// name (a command line, a tool for a language model, a remote window) does the same as the keys.
func TestAnActionAskedForByItsNameDoesWhatItsKeyDoes(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go", ReadOnly: true})
	window := newWindow(test, application)
	window.Frames(2)
	if err := application.catalog.Run("toggle-sidebar"); err != nil {
		test.Fatal(err)
	}
	if !application.SidebarFolded() || application.focus != viewerPane {
		test.Error("toggle-sidebar, asked for by its name, did not fold the sidebar as ⌘⇧E does")
	}
	if err := application.catalog.Run("read-only"); err != nil || application.settings.ReadOnly {
		test.Errorf("read-only, asked for by its name, gave %v and left the files read-only", err)
	}
	if err := application.catalog.Run("fold-the-moon"); !errors.Is(err, action.Unknown) {
		test.Errorf("a name no action has gave %v", err)
	}
}
