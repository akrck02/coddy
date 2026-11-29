package window

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/go-renderer/input"
)

// A key goes to the innermost command that can act on it: Tab is the finder's while it is open,
// and the window's, moving between the panes, once it is closed.
func TestAKeyGoesToTheInnermostCommandThatCanActOnIt(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go", ReadOnly: true})
	window := newWindow(test, application)
	window.Frames(2)
	application.focus = sidebarPane
	press(window, input.KeyF, input.KeySuper)
	press(window, input.KeyTab)
	if !application.finder.Open || application.finder.Scope != finder.NamesScope || application.focus != sidebarPane {
		test.Fatalf("with the finder open, Tab left it open %v on scope %v and the focus on %v", application.finder.Open, application.finder.Scope, application.focus)
	}
	application.finder.Open = false
	window.Frames(1)
	press(window, input.KeyTab)
	if application.focus != viewerPane {
		test.Errorf("with the finder closed, Tab left the focus on %v, want the file open", application.focus)
	}
}
