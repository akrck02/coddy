package viewer

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/go-renderer/draw2d"
)

// colourPause is how long typing must stop before the file is coloured again.
const colourPause = 300 * time.Millisecond

// startEditing makes the buffer of a document that can be edited, or drops it.
func (view *Viewer) startEditing() {
	document := view.Document
	if !document.Editable {
		view.Edit = nil
		return
	}
	view.Edit = text.New(document.Text)
	view.editedFrom = document.Stamp
	view.coloured, view.colouredVersion = document.NewLines, view.Edit.Version()
	view.indent = "    "
	if strings.HasPrefix(document.Text, "\t") || strings.Contains(document.Text, "\n\t") {
		view.indent = "\t"
	}
}

// keepEditing keeps the buffer when the file it edits is read again: its edits not saved, or its
// caret when the text read is the same. Otherwise the buffer starts again from what was read.
func (view *Viewer) keepEditing() {
	buffer, document := view.Edit, view.Document
	switch {
	case buffer != nil && buffer.Modified():
		// the edits stay, still measured against the file as they started from it
	case buffer == nil || !document.Editable:
		view.startEditing()
	case buffer.Text() == document.Text:
		view.coloured, view.colouredVersion = document.NewLines, buffer.Version()
	default:
		caret := buffer.Caret()
		view.startEditing()
		view.Edit.Place(caret, false)
	}
}

// Unsaved tells whether the file open has edits not saved.
func (view *Viewer) Unsaved() bool { return view.showing && view.Edit != nil && view.Edit.Modified() }

// EditedFrom is what the file was when the edits started from it, for saving over it safely.
func (view *Viewer) EditedFrom() codebase.Stamp { return view.editedFrom }

// Saved records that the buffer was written: what it wrote, and the file's stamp now.
func (view *Viewer) Saved(content string, stamp codebase.Stamp) {
	view.Edit.MarkSaved()
	view.editedFrom, view.savedAt = stamp, time.Now()
	if view.Document != nil {
		view.Document.Text, view.Document.Stamp = content, stamp
	}
}

// Discard drops the edits not saved, going back to the file as read.
func (view *Viewer) Discard() {
	if view.Document != nil {
		view.startEditing()
	}
}

// Editable tells whether the file shown can take the keyboard to be edited: whole, and read from
// disk as text.
func (view *Viewer) Editable() bool {
	return view.showing && view.Edit != nil && view.Mode == FileView && !view.Formatted()
}

// fileLine is a line of the file view: of the buffer when the file is edited, coloured as it was
// last coloured while its text is the same, plain otherwise.
func (view *Viewer) fileLine(index int) highlight.Line {
	if view.Edit == nil {
		return view.lines()[index]
	}
	if view.colouredVersion == view.Edit.Version() && index < len(view.coloured) {
		return view.coloured[index]
	}
	plain := highlight.Uncoloured(view.Edit.Line(index))
	if index < len(view.coloured) && view.coloured[index].Text() == plain.Text() {
		return view.coloured[index]
	}
	return plain
}

// fileLineCount is how many lines the file view shows.
func (view *Viewer) fileLineCount() int {
	if view.Edit != nil {
		return view.Edit.LineCount()
	}
	return len(view.lines())
}

// Apply runs a change on the buffer, as a command of the window does (undo, paste…), then keeps
// the caret in sight when the change moved it or the text, and colours the file again once typing stops.
func (view *Viewer) Apply(window Window, change func(buffer *text.Buffer)) {
	if view.Edit == nil {
		return
	}
	version, caret := view.Edit.Version(), view.Edit.Caret()
	change(view.Edit)
	// only a caret that moved, or a text that changed, is brought into sight: Type runs every frame,
	// and the code scrolled away from the caret must stay where it was scrolled to
	if view.Edit.Caret() != caret || view.Edit.Version() != version {
		view.revealCaret()
	}
	if view.Edit.Version() != version {
		view.colourLater(window)
	}
}

// TypeText types what the keyboard typed in this frame into the file being edited: the
// characters, not the keys that move or delete, which are the editor's actions.
func (view *Viewer) TypeText(window Window, keys pane.Keys) {
	if keys.Command() || keys.TypedText() == "" {
		return // a key with Command types nothing, even where the system gives its character
	}
	view.Apply(window, func(buffer *text.Buffer) {
		for _, character := range keys.TypedText() {
			if unicode.IsPrint(character) {
				buffer.Insert(string(character))
			}
		}
	})
}

// indentBefore is the indentation of the caret's line, as far as the caret: Enter at the start of
// a line or inside its indent keeps only what is before the caret.
func indentBefore(buffer *text.Buffer) string {
	caret := buffer.Caret()
	before := string([]rune(buffer.Line(caret.Line))[:caret.Column])
	return before[:len(before)-len(strings.TrimLeft(before, " \t"))]
}

// colourLater colours the buffer again in the background, once typing has stopped for a moment;
// a newer edit replaces the job waiting.
func (view *Viewer) colourLater(window Window) {
	buffer, content, version, path := view.Edit, view.Edit.Text(), view.Edit.Version(), view.Reference.Path
	pause := view.ColourPause
	window.Run("colour the file edited", func(stop context.Context) func() {
		if pause > 0 {
			select {
			case <-stop.Done():
				return nil
			case <-time.After(pause):
			}
		}
		lines := highlight.Lines(path, content)
		return func() {
			if view.Edit == buffer && buffer.Version() == version {
				view.coloured, view.colouredVersion = lines, version
			}
		}
	})
}

// revealCaret scrolls as little as possible to show the caret, a few characters in from the side.
func (view *Viewer) revealCaret() {
	caret := view.Edit.Caret()
	view.List.Reveal(caret.Line)
	if view.charWidth <= 0 || view.codeWidth <= 0 {
		return
	}
	x := float32(highlight.Column(view.Edit.Line(caret.Line), caret.Column)) * view.charWidth
	margin := view.charWidth * sidewaysCharacters
	switch {
	case x < view.List.OffsetX+margin:
		view.List.OffsetX = max(x-margin, 0)
	case x > view.List.OffsetX+view.codeWidth-margin:
		view.List.OffsetX = x - view.codeWidth + margin
		view.List.Width = max(view.List.Width, x+margin)
	}
}

// positionAt is the place in the buffer under a point of the code.
func (view *Viewer) positionAt(x, y float32) text.Position {
	line := view.List.RowOf(y)
	line = max(min(line, view.Edit.LineCount()-1), 0)
	place := (x - view.codeLeft + view.List.OffsetX) / max(view.charWidth, 1)
	return text.Position{Line: line, Column: highlight.CharacterAt(view.Edit.Line(line), place)}
}

// followPointer places the caret where the code is clicked, selects a word on a double click,
// and selects while the pointer drags.
func (view *Viewer) followPointer(keys pane.Keys, x, y float32, clicked bool) {
	switch {
	case clicked && x >= view.codeLeft:
		position := view.positionAt(x, y)
		if keys.Clicks() == 2 {
			view.Edit.SelectWord(position)
		} else {
			view.Edit.Place(position, keys.Shift())
		}
		view.selecting = true
	case view.selecting && keys.Holding():
		view.Edit.Place(view.positionAt(x, y), true)
		view.revealCaret()
	default:
		view.selecting = false
	}
}

// paintSelection paints the part of a line the selection covers, and past its end when the
// selection goes on to the next line.
func (view *Viewer) paintSelection(painter painting, index int, top float32) {
	start, end, selected := view.Edit.Selection()
	if !selected || index < start.Line || index > end.Line {
		return
	}
	line := view.Edit.Line(index)
	from, to := 0, highlight.Column(line, len([]rune(line)))
	if index == start.Line {
		from = highlight.Column(line, start.Column)
	}
	extra := float32(0)
	if index == end.Line {
		to = highlight.Column(line, end.Column)
	} else {
		extra = view.charWidth / 2 // the line break selected
	}
	x := painter.codeArea.X + float32(from)*view.charWidth - view.List.OffsetX
	area := draw2d.Rectangle{X: x, Y: top, Width: float32(to-from)*view.charWidth + extra, Height: view.rowHeight}
	painter.drawing.PushClip(painter.codeArea)
	painter.drawing.Rectangle(area, 0, painter.context.Theme.Selection, draw2d.Color{}, 0)
	painter.drawing.PopClip()
}

// paintCaret paints the caret on its line, as a thin bar before the character it stands at.
func (view *Viewer) paintCaret(painter painting, index int, top float32) {
	caret := view.Edit.Caret()
	if caret.Line != index {
		return
	}
	column := highlight.Column(view.Edit.Line(index), caret.Column)
	x := painter.codeArea.X + float32(column)*view.charWidth - view.List.OffsetX
	if x < painter.codeArea.X-1 || x > painter.codeArea.Right() {
		return
	}
	bar := draw2d.Rectangle{X: x - 1, Y: top + 2, Width: 2, Height: view.rowHeight - 4}
	painter.drawing.Rectangle(bar, 0, painter.context.Theme.Primary, draw2d.Color{}, 0)
}
