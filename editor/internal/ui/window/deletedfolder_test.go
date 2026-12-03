package window

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akrck02/go-renderer/input"
)

// A file deleted on disk keeps its buffer so it can be saved again, even when its folder went with
// it, as a checkout of a branch without that folder does: Keep mine writes it back, folder and all.
func TestAFileDeletedWithItsFolderIsSavedBackByKeepMine(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "// ")
	want := application.viewer.Editing.Buffer.Text()
	if err := os.RemoveAll(filepath.Dir(path)); err != nil {
		test.Fatal(err)
	}
	application.projects.refresh(0)
	window.Frames(1)
	press(window, input.KeyS, input.KeySuper)
	window.Frames(1)
	if !application.edits.conflict.Open {
		test.Fatalf("saving over a deleted file did not ask: %v", window.Texts())
	}
	application.edits.keepMine()
	window.Frames(1)
	content, err := os.ReadFile(path)
	if err != nil || string(content) != want {
		test.Errorf("Keep mine left the file as %q (%v), want the buffer's text; the window shows %v", content, err, window.Texts())
	}
}
