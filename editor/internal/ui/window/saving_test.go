package window

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

// editingKeeper opens the file the development left alone, whole, with the keyboard in it.
func editingKeeper(test *testing.T) (*Window, *uitest.Window, string) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/keeper.go"})
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	application.viewer.SetMode(viewer.FileView)
	if !application.keyboard.Types(application.viewer.Editable()) {
		test.Fatal("keeper.go is not being edited")
	}
	return application, window, filepath.Join(application.workspace.Projects[0].Path, "src", "keeper.go")
}

func TestASavedFileShowsAsChanged(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "// ")
	press(window, input.KeyS, input.KeySuper)
	content, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(content), "// package lamp") {
		test.Fatalf("the file on disk holds %q", content)
	}
	if application.viewer.Editing.Unsaved() {
		test.Error("the file still has edits not saved")
	}
	if _, changed := application.workspace.Projects[0].ChangeOf("src/keeper.go"); !changed {
		test.Error("the project does not count the file saved as changed")
	}
	if counts := application.workspace.Projects[0].Counts["src/keeper.go"]; counts.Added != 1 || counts.Removed != 1 {
		test.Errorf("the file saved counts +%d −%d, want +1 −1", counts.Added, counts.Removed)
	}
	if application.viewer.Editing.Buffer == nil || application.viewer.Editing.Buffer.Caret().Column != 3 {
		test.Error("saving lost the caret")
	}
	window.Frames(1)
	if application.toast.Text() != "" {
		test.Errorf("saving showed a note, %q, where the title's mark says it", application.toast.Text())
	}
}

func TestSavingAFileChangedOnDiskAsks(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	os.WriteFile(path, []byte("theirs\n"), 0o644)
	press(window, input.KeyS, input.KeySuper)
	if !application.edits.conflict.Open {
		test.Fatal("saving over a file changed on disk did not ask")
	}
	if content, _ := os.ReadFile(path); string(content) != "theirs\n" {
		test.Fatalf("the file was written before the answer: %q", content)
	}
	answer(test, window, "Keep mine")
	if content, _ := os.ReadFile(path); !strings.HasPrefix(string(content), "xpackage") {
		test.Errorf("keeping mine wrote %q", content)
	}
}

func TestTakingTheirsReadsTheFileAgain(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	os.WriteFile(path, []byte("theirs\n"), 0o644)
	press(window, input.KeyS, input.KeySuper)
	answer(test, window, "Take theirs")
	if application.viewer.Editing.Buffer == nil || application.viewer.Editing.Buffer.Text() != "theirs\n" || application.viewer.Editing.Unsaved() {
		test.Error("taking theirs did not show the file as it is on disk")
	}
}

func TestClosingAnEditedFileAsks(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	other := workspace.FileReference{Project: 0, Path: "src/lamp.go"}
	application.OpenFile(other)
	window.Frames(2)
	if !application.edits.unsaved.Open || application.viewer.Reference == other {
		test.Fatal("opening another file did not ask about the edits")
	}
	answer(test, window, "Cancel")
	if application.viewer.Reference == other || !application.viewer.Editing.Unsaved() {
		test.Fatal("cancelling lost the file or its edits")
	}
	application.OpenFile(other)
	window.Frames(2)
	answer(test, window, "Don't save")
	if application.viewer.Reference != other {
		test.Error("not saving did not open the other file")
	}
	if content, _ := os.ReadFile(path); strings.HasPrefix(string(content), "x") {
		test.Error("not saving saved")
	}
}

func TestQuittingWithEditsAsks(test *testing.T) {
	application, window, _ := editingKeeper(test)
	typeText(window, "x")
	press(window, input.KeyQ, input.KeySuper)
	if !application.edits.unsaved.Open {
		test.Error("⌘Q with edits not saved did not ask")
	}
}

func TestAnEditedFileShowsADot(test *testing.T) {
	application, window, _ := editingKeeper(test)
	typeText(window, "x")
	if shown := strings.Join(window.Texts(), " "); !strings.Contains(shown, "keeper.go ●") {
		test.Errorf("the header shows no dot after the name: %q", shown)
	}
	if !application.opened.HasUnsaved(application.viewer.Reference) {
		test.Error("the tree is not told the file is not saved")
	}
}

// answer presses a button of the question open.
func answer(test *testing.T, window *uitest.Window, button string) {
	test.Helper()
	if err := window.Click(button); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
}

func TestSavingAfterReadingAgainStillAsksAboutAChangeOnDisk(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	os.WriteFile(path, []byte("theirs\n"), 0o644)
	press(window, input.KeyR, input.KeySuper)
	press(window, input.KeyS, input.KeySuper)
	if !application.edits.conflict.Open {
		test.Error("after ⌘R, saving overwrote a change on disk without asking")
	}
	if content, _ := os.ReadFile(path); string(content) != "theirs\n" {
		test.Errorf("the change on disk was overwritten: %q", content)
	}
}

func TestCountingOnlyCommitsAsksBeforeLosingEdits(test *testing.T) {
	application, window, _ := editingKeeper(test)
	typeText(window, "x")
	press(window, input.KeyW, input.KeySuper, input.KeyShift)
	if !application.edits.unsaved.Open || !application.workspace.WorkingTree {
		test.Fatal("⌘⇧W read the files again without asking about the edits")
	}
	answer(test, window, "Cancel")
	if !application.viewer.Editing.Unsaved() {
		test.Error("cancelling lost the edits")
	}
}

func TestSavingWhileTheFileIsReadAgainDoesNotCrash(test *testing.T) {
	application, window, _ := editingKeeper(test)
	typeText(window, "x")
	application.viewer.Document = nil // as Reopen leaves it until the file is read again
	typeText(window, "d")             // types, rather than switching to the diff
	if !strings.HasPrefix(application.viewer.Editing.Buffer.Text(), "xd") || application.viewer.Mode != viewer.FileView {
		test.Error("a letter typed while the file was read again ran a command")
	}
	if !application.edits.save() {
		test.Error("the edits could not be saved while the file was read again")
	}
}

func TestSavingInTheReviewModeKeepsTheWholeFile(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true,
		Open: "lighthouse/src/lamp.go", Mode: "Review"})
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	press(window, input.KeyD, input.KeySuper)
	typeText(window, "// ")
	press(window, input.KeyS, input.KeySuper)
	if application.viewer.Mode != viewer.FileView || !application.keyboard.Types(application.viewer.Editable()) {
		test.Error("saving went back to the diff and stopped editing")
	}
}

func TestSavingFromTheQuestionAfterAConflictStillOpensTheOtherFile(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	os.WriteFile(path, []byte("theirs\n"), 0o644)
	other := workspace.FileReference{Project: 0, Path: "src/lamp.go"}
	application.OpenFile(other)
	window.Frames(2)
	answer(test, window, "Save")
	answer(test, window, "Keep mine")
	if application.viewer.Reference != other {
		test.Error("after keeping mine, the file asked for did not open")
	}
}

// Esc on the question about edits is a Cancel: the file and its edits stay, and keeping them
// over a change on disk later does not then open the file that was asked for.
func TestEscOnTheQuestionAboutEditsForgetsWhatWasAskedFor(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	edited := application.viewer.Reference
	application.OpenFile(workspace.FileReference{Project: 0, Path: "src/lamp.go"})
	window.Frames(2)
	if !application.edits.unsaved.Open {
		test.Fatal("opening another file did not ask about the edits")
	}
	press(window, input.KeyEscape)
	window.Frames(2)
	if application.edits.unsaved.Open || application.viewer.Reference != edited || !application.viewer.Editing.Unsaved() {
		test.Fatal("Esc did not leave the edited file open with its edits")
	}
	if err := os.WriteFile(path, []byte("theirs\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	press(window, input.KeyS, input.KeySuper)
	answer(test, window, "Keep mine")
	window.Frames(2)
	if content, _ := os.ReadFile(path); !strings.HasPrefix(string(content), "xpackage") {
		test.Fatalf("keeping mine wrote %q", content)
	}
	if application.viewer.Reference != edited {
		test.Errorf("keeping mine after Esc opened %s, the file asked for before", application.viewer.Reference.Path)
	}
}

// Unsaved edits over a file another program changed are kept, and the title says so at once,
// before saving asks; saving clears it.
func TestAnEditedFileChangedOnDiskSaysSoInItsTitle(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	os.WriteFile(path, []byte("theirs\n"), 0o644)
	application.projects.refresh(0)
	window.Frames(1)
	if text := application.viewer.Editing.Buffer.Text(); !strings.HasPrefix(text, "xpackage") {
		test.Errorf("the edits were not kept: %q", text)
	}
	if !slices.Contains(window.Texts(), viewer.ChangedOnDisk) {
		test.Errorf("the title does not say the file changed on disk: %v", window.Texts())
	}
	press(window, input.KeyS, input.KeySuper)
	answer(test, window, "Keep mine")
	window.Frames(1)
	if slices.Contains(window.Texts(), viewer.ChangedOnDisk) {
		test.Error("once saved, the title still says the file changed on disk")
	}
}

// A file deleted on disk keeps its text in the viewer, clean or edited, tracked or not, so it can be
// saved again; the title says it was deleted.
func TestAFileDeletedOnDiskKeepsItsBuffer(test *testing.T) {
	for _, untracked := range []bool{false, true} {
		for _, edited := range []bool{false, true} {
			application, window, path := editingKeeper(test)
			if untracked {
				path = filepath.Join(filepath.Dir(path), "lantern.go")
				os.WriteFile(path, []byte("package lamp\n"), 0o644)
				application.projects.refresh(0)
				application.OpenFile(workspace.FileReference{Project: 0, Path: "src/lantern.go"})
				window.Frames(1)
			}
			if edited {
				typeText(window, "x")
			}
			want := application.viewer.Editing.Buffer.Text()
			os.Remove(path)
			application.projects.refresh(0)
			window.Frames(1)
			if buffer := application.viewer.Editing.Buffer; buffer == nil || buffer.Text() != want {
				test.Errorf("untracked %v, edited %v: the buffer was dropped or changed", untracked, edited)
				continue
			}
			if !slices.Contains(window.Texts(), viewer.DeletedOnDisk) {
				test.Errorf("untracked %v, edited %v: the title does not say the file was deleted: %v", untracked, edited, window.Texts())
			}
		}
	}
}
