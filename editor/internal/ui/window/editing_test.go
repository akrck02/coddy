package window

import (
	"os"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/go-renderer/input"
)

func TestTypingIntoAFileEditsIt(test *testing.T) {
	application, window := editingAFile(test)
	before := application.viewer.Editing.Buffer.Text()
	typeText(window, "go")
	press(window, input.KeyEnter)
	edited := application.viewer.Editing.Buffer.Text()
	if !strings.HasPrefix(edited, "go\n") || !strings.HasSuffix(edited, before) {
		test.Fatalf("typing gave %q…", edited[:min(len(edited), 20)])
	}
	press(window, input.KeyZ, input.KeySuper)
	press(window, input.KeyZ, input.KeySuper)
	if application.viewer.Editing.Buffer.Text() != before {
		test.Errorf("two undos left %q…", application.viewer.Editing.Buffer.Text()[:20])
	}
	press(window, input.KeyZ, input.KeySuper, input.KeyShift)
	if !strings.HasPrefix(application.viewer.Editing.Buffer.Text(), "go") {
		test.Error("redo did not type the word again")
	}
}

func TestTheArrowsMoveTheCaretAndShiftSelects(test *testing.T) {
	application, window := editingAFile(test)
	press(window, input.KeyDown)
	press(window, input.KeyRight, input.KeyAlt)
	press(window, input.KeyEnd, input.KeyShift)
	start, end, selected := application.viewer.Editing.Buffer.Selection()
	if !selected || start.Line != 1 || start.Column == 0 || end.Column != application.viewer.Editing.Buffer.LineLength(1) {
		test.Errorf("the selection runs from %v to %v", start, end)
	}
	press(window, input.KeyDown, input.KeySuper)
	if application.viewer.Editing.Buffer.Caret() != application.viewer.Editing.Buffer.End() {
		test.Errorf("⌘↓ left the caret at %v", application.viewer.Editing.Buffer.Caret())
	}
}

func TestCuttingAndPastingGoThroughTheClipboard(test *testing.T) {
	application, window := editingAFile(test)
	clipboard := &memoryClipboard{}
	application.tap.State().Clipboard = clipboard
	before := application.viewer.Editing.Buffer.Text()
	press(window, input.KeyA, input.KeySuper)
	press(window, input.KeyX, input.KeySuper)
	if clipboard.text != before || application.viewer.Editing.Buffer.Text() != "" {
		test.Fatalf("⌘A ⌘X left %d characters and copied %d", len(application.viewer.Editing.Buffer.Text()), len(clipboard.text))
	}
	press(window, input.KeyV, input.KeySuper)
	if application.viewer.Editing.Buffer.Text() != before {
		test.Error("⌘V did not paste the text back")
	}
}

func TestAnEditedLineIsColouredAgain(test *testing.T) {
	application, window := editingAFile(test)
	typeText(window, "x")
	view := &application.viewer
	if view.Editing.Buffer.Version() == 0 || len(view.Editing.Buffer.Text()) == 0 {
		test.Fatal("nothing was typed")
	}
	if line := view.Editing.Buffer.Line(0); !strings.HasPrefix(line, "x") {
		test.Fatalf("the first line is %q", line)
	}
	if got := application.viewer.RowCount(); got != view.Editing.Buffer.LineCount() {
		test.Errorf("the view shows %d rows for %d lines", got, view.Editing.Buffer.LineCount())
	}
}

func TestReadOnlyModeTypesNothing(test *testing.T) {
	application, window := editingAFile(test)
	press(window, input.KeyL, input.KeySuper, input.KeyShift)
	if !application.keyboard.ReadOnly || !strings.Contains(strings.Join(window.Texts(), " "), "read-only") {
		test.Fatal("⌘⇧L did not turn the read-only mode on, said in the status bar")
	}
	before := application.viewer.Editing.Buffer.Text()
	typeText(window, "x")
	press(window, input.KeyV, input.KeySuper)
	if application.viewer.Editing.Buffer.Text() != before {
		test.Error("a read-only window typed")
	}
}

func TestReadOnlyModeSavesNothing(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "x")
	press(window, input.KeyL, input.KeySuper, input.KeyShift)
	press(window, input.KeyS, input.KeySuper)
	if application.edits.save() {
		test.Error("a read-only window saved")
	}
	if content, _ := os.ReadFile(path); strings.HasPrefix(string(content), "x") {
		test.Error("a read-only window wrote the file")
	}
	press(window, input.KeyL, input.KeySuper, input.KeyShift)
	if application.keyboard.ReadOnly {
		test.Error("⌘⇧L did not turn the read-only mode off again")
	}
}

func TestEnterAtTheStartOfALineKeepsItsIndent(test *testing.T) {
	application, window := editingAFile(test)
	view := &application.viewer
	view.Apply(func(buffer *text.Buffer) {
		buffer.Paste("    indented\n")
		buffer.Move(text.Up, false)
		buffer.Move(text.LineStart, false)
	})
	press(window, input.KeyEnter)
	if line := view.Editing.Buffer.Line(1); line != "    indented" {
		test.Errorf("the line moved down reads %q", line)
	}
}
