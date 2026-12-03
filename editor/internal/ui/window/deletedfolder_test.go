package window

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/viewer"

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

// A file deleted on disk that comes back as it was read is no longer said deleted, and the edits
// over it stay.
func TestAFileThatComesBackIsNoLongerSaidDeleted(test *testing.T) {
	application, window, path := editingKeeper(test)
	original, err := os.ReadFile(path)
	if err != nil {
		test.Fatal(err)
	}
	typeText(window, "// ")
	want := application.viewer.Editing.Buffer.Text()
	if err := os.Remove(path); err != nil {
		test.Fatal(err)
	}
	application.projects.refresh(0)
	window.Frames(1)
	if !slices.Contains(window.Texts(), viewer.DeletedOnDisk) {
		test.Fatalf("the title does not say the file was deleted: %v", window.Texts())
	}
	if err := os.WriteFile(path, original, 0o644); err != nil {
		test.Fatal(err)
	}
	application.projects.refresh(0)
	window.Frames(1)
	shown := window.Texts()
	if slices.Contains(shown, viewer.DeletedOnDisk) || slices.Contains(shown, viewer.ChangedOnDisk) {
		test.Errorf("the file came back as read and the title still says %v", shown)
	}
	if buffer := application.viewer.Editing.Buffer; buffer == nil || buffer.Text() != want {
		test.Error("the edits were lost when the file came back")
	}
}

// Undoing every edit over a file changed on disk leaves a buffer with nothing to keep: it shows
// the file as it is on disk now, and the title no longer says it changed.
func TestUndoingTheEditsOverAFileChangedOnDiskShowsTheDisk(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	if err := os.WriteFile(path, []byte("theirs\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	application.projects.refresh(0)
	window.Frames(1)
	press(window, input.KeyZ, input.KeySuper)
	window.Frames(1)
	if application.viewer.Editing.Unsaved() {
		test.Fatal("one undo did not take the buffer back to the file as read")
	}
	if text := application.viewer.Editing.Buffer.Text(); text != "theirs\n" {
		test.Errorf("with no edits left the buffer shows %q, not the file on disk", text)
	}
	if slices.Contains(window.Texts(), viewer.ChangedOnDisk) {
		test.Error("with no edits left the title still says the file changed on disk")
	}
}
