package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

// mooringLine is a line indented by tabs, with a character outside the basic plane before the
// name: a tab is one character to a server but up to four columns drawn, and the anchor's wave two
// UTF-16 units.
const mooringLine = "\t\t_ = \"⚓🌊\"; _ = lamp.Keeper{}"

// followingNamesAfterTabs opens a Go file of harbour whose use of Keeper comes after tabs and the
// wave, with the fake server reading every Go project, and gives the place of Keeper's K.
func followingNamesAfterTabs(test *testing.T) (*Window, *uitest.Window, viewer.Place) {
	folder := makeRepository(test)
	addHarbour(test, folder)
	mooring := "package harbour\n\nfunc moor() {\n" + mooringLine + "\n}\n"
	if err := os.WriteFile(filepath.Join(folder, "harbour", "src", "moor.go"), []byte(mooring), 0o644); err != nil {
		test.Fatal(err)
	}
	servers := []languageserver.Server{{Name: "fakels", Command: fakeServer(test), Languages: []string{"go"}, OnePerWindow: true}}
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true,
		Open: "harbour/src/moor.go", Servers: servers})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	application.viewer.SetMode(viewer.FileView)
	window.Frames(1)
	keeper := len([]rune(mooringLine[:strings.Index(mooringLine, "Keeper")]))
	return application, window, viewer.Place{Line: 3, Column: keeper + 1}
}

// A name after tabs and a character of two UTF-16 units is followed where it is drawn, by key and
// by click alike: the server is asked at the character it counts.
func TestANameAfterTabsAndAWideCharacterGoesToItsDeclaration(test *testing.T) {
	application, window, keeper := followingNamesAfterTabs(test)
	application.viewer.PlaceCaret(keeper)
	press(window, input.KeyF12)
	if !isAt(application, "lighthouse", "src/keeper.go", 4) {
		test.Errorf("F12 on Keeper opened %s at line %d, want src/keeper.go at line 4 (%s)",
			application.viewer.Reference.Path, application.viewer.MarkedLine, application.toast.Text())
	}

	application, window, keeper = followingNamesAfterTabs(test)
	x, y := application.viewer.PointOf(keeper)
	window.HoldKey(input.KeySuper)
	window.ClickAt(x, y)
	window.ReleaseKey(input.KeySuper)
	window.Frames(2)
	if !isAt(application, "lighthouse", "src/keeper.go", 4) {
		test.Errorf("⌘-click on Keeper opened %s at line %d, want src/keeper.go at line 4 (%s)",
			application.viewer.Reference.Path, application.viewer.MarkedLine, application.toast.Text())
	}
}

// Resting on a name after tabs and a wide character shows the server's card for that name.
func TestHoverAfterTabsAndAWideCharacterShowsTheNamesCard(test *testing.T) {
	application, window, keeper := followingNamesAfterTabs(test)
	window.MoveTo(application.viewer.PointOf(keeper))
	window.Frames(3)
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "Keeper from the fake server") {
		test.Errorf("resting on Keeper shows no card of it: %q", application.navigator.Card().Text)
	}
}
