package window

import (
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/plugins"
)

// The note of an action that crashed names the action, so a person knows which one to try again.
func TestAnActionThatCrashesIsToldByItsName(test *testing.T) {
	plugin := fakePlugin(test)
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, WorkingTree: true,
		Open: "lighthouse/src/lamp.go", Plugins: []*plugins.Plugin{plugin}})
	newWindow(test, application)
	application.pluginMenu.RunAction(plugin, "crash")
	if said := application.toast.Text(); !strings.Contains(said, "fake: crash") {
		test.Errorf("the crash was told %q, want it to name the action, fake: crash", said)
	}
}
