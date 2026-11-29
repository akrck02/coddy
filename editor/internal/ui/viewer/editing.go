package viewer

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
)

// colourPause is how long typing must stop before the file is coloured again.
const colourPause = 300 * time.Millisecond

// editing is a file being edited: its buffer, the file it started from, and its colours. It knows
// nothing of how the file is shown.
type editing struct {
	// Edit is the buffer, nil while the file shown cannot be edited
	Edit *text.Buffer
	// coloured are the buffer's lines as last coloured, for its version colouredVersion
	coloured        []highlight.Line
	colouredVersion int
	indent          string // what Tab types: a tab, or spaces, as the file indents
	// editedFrom is the file the edits started from: saving checks the disk against it
	editedFrom document.Stamp
}

// startEditing makes the buffer of a document that can be edited, or drops it.
func (edit *editing) startEditing(document *document.Document) {
	if !document.Editable {
		edit.Edit = nil
		return
	}
	edit.Edit = text.New(document.Text)
	edit.editedFrom = document.Stamp
	edit.coloured, edit.colouredVersion = document.NewLines, edit.Edit.Version()
	edit.indent = "    "
	if strings.HasPrefix(document.Text, "\t") || strings.Contains(document.Text, "\n\t") {
		edit.indent = "\t"
	}
}

// keepEditing keeps unsaved edits over a document read again, or the caret when its text is the same.
func (edit *editing) keepEditing(document *document.Document) {
	buffer := edit.Edit
	switch {
	case buffer != nil && buffer.Modified():
		// unsaved edits stay, measured against the file they started from
	case buffer == nil || !document.Editable:
		edit.startEditing(document)
	case buffer.Text() == document.Text:
		edit.coloured, edit.colouredVersion = document.NewLines, buffer.Version()
	default:
		caret := buffer.Caret()
		edit.startEditing(document)
		edit.Edit.Place(caret, false)
	}
}

// colouredLine is a line of the buffer: as coloured last, or plain while its colours are not
// made again since it changed.
func (edit *editing) colouredLine(index int) highlight.Line {
	if edit.colouredVersion == edit.Edit.Version() && index < len(edit.coloured) {
		return edit.coloured[index]
	}
	plain := highlight.Uncoloured(edit.Edit.Line(index))
	if index < len(edit.coloured) && edit.coloured[index].Text() == plain.Text() {
		return edit.coloured[index]
	}
	return plain
}

// Unsaved tells whether the file open has edits not saved.
func (view *Viewer) Unsaved() bool { return view.showing && view.Edit != nil && view.Edit.Modified() }

// EditedFrom is what the file was when the edits started from it, for saving over it safely.
func (view *Viewer) EditedFrom() document.Stamp { return view.editedFrom }

// SavedAt is when the file was saved last, zero for never.
func (view *Viewer) SavedAt() time.Time { return view.savedAt }

// Saved records that the buffer was written: what it wrote, and the file's stamp now.
func (view *Viewer) Saved(content string, stamp document.Stamp) {
	view.Edit.MarkSaved()
	view.editedFrom, view.savedAt = stamp, time.Now()
	if view.Document != nil {
		view.Document.Text, view.Document.Stamp = content, stamp
	}
}

// Discard drops the edits not saved, going back to the file as read.
func (view *Viewer) Discard() {
	if view.Document != nil {
		view.startEditing(view.Document)
	}
}

// Editable tells whether the file shown can be edited: whole, and read from disk as text.
func (view *Viewer) Editable() bool {
	return view.showing && view.Edit != nil && view.Mode == FileView && !view.Formatted()
}

// Apply runs a change on the buffer, as a command of the window does (undo, paste…), then keeps
// the caret in sight when the change moved it or the text, and colours the file again once typing stops.
func (view *Viewer) Apply(window Window, change func(buffer *text.Buffer)) {
	if view.Edit == nil {
		return
	}
	version, caret := view.Edit.Version(), view.Edit.Caret()
	change(view.Edit)
	// Type runs every frame: scroll only when something moved, not away from where the reader scrolled
	if view.Edit.Caret() != caret || view.Edit.Version() != version {
		view.revealCaret()
	}
	if view.Edit.Version() != version {
		view.colourLater(window)
	}
}

// TypeText types what the keyboard typed in this frame into the file being edited: the
// characters, not the keys that move or delete, which are the editor's actions.
func (view *Viewer) TypeText(window Window, keys frame.Keys) {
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

// indentBefore is the caret line's indentation, up to the caret.
func indentBefore(buffer *text.Buffer) string {
	caret := buffer.Caret()
	before := string([]rune(buffer.Line(caret.Line))[:caret.Column])
	return before[:len(before)-len(strings.TrimLeft(before, " \t"))]
}

// colourLater colours the buffer again once typing pauses; a newer edit replaces the waiting job.
func (view *Viewer) colourLater(window Window) {
	buffer, content, version, path := view.Edit, view.Edit.Text(), view.Edit.Version(), view.Reference.Path
	pause := view.ColourPause
	view.models.Work.Run("colour the file edited", func(stop context.Context) func() {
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
