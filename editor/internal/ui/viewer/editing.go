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
	"github.com/akrck02/coddy/editor/internal/work"
)

// colourPause is how long typing must stop before the file is coloured again.
const colourPause = 300 * time.Millisecond

// Editing is a file being edited: its buffer, the file it started from, and its colours. It knows
// nothing of how the file is shown.
type Editing struct {
	// Buffer is the text edited, nil while the file shown cannot be edited
	Buffer *text.Buffer
	// ColourPause waits before colouring the buffer again; 0 colours it at once
	ColourPause time.Duration
	// document is the file read last, which Discard goes back to and Saved writes into
	document *document.Document
	// coloured are the buffer's lines as last coloured, for its version colouredVersion
	coloured        []highlight.Line
	colouredVersion int
	indent          string // what Tab types: a tab, or spaces, as the file indents
	// editedFrom is the file the edits started from: saving checks the disk against it
	editedFrom document.Stamp
	savedAt    time.Time
	// onDisk is what happened on disk under the buffer since it was read: "", ChangedOnDisk or DeletedOnDisk
	onDisk string
}

// What happened on disk to a file under its buffer, as its title says it.
const (
	ChangedOnDisk = "changed on disk"
	DeletedOnDisk = "deleted on disk"
)

// start makes the buffer of a document that can be edited, or drops it.
func (edit *Editing) start(document *document.Document) {
	edit.document, edit.onDisk = document, ""
	if !document.Editable {
		edit.Buffer = nil
		return
	}
	edit.Buffer = text.New(document.Text)
	edit.editedFrom = document.Stamp
	edit.coloured, edit.colouredVersion = document.NewLines, edit.Buffer.Version()
	edit.indent = "    "
	if strings.HasPrefix(document.Text, "\t") || strings.Contains(document.Text, "\n\t") {
		edit.indent = "\t"
	}
}

// keep keeps unsaved edits over a document read again, or the caret when its text is the same; a
// file deleted on disk keeps its buffer, to save it again.
func (edit *Editing) keep(document *document.Document) {
	buffer := edit.Buffer
	edit.onDisk = ""
	switch {
	case buffer != nil && document.Missing:
		edit.document, edit.onDisk = document, DeletedOnDisk
	case buffer != nil && buffer.Modified():
		edit.document = document // unsaved edits stay, measured against the file they started from
		if document.Stamp != edit.editedFrom {
			edit.onDisk = ChangedOnDisk
		}
	case buffer == nil || !document.Editable:
		edit.start(document)
	case buffer.Text() == document.Text:
		edit.document = document
		edit.coloured, edit.colouredVersion = document.NewLines, buffer.Version()
	default:
		caret := buffer.Caret()
		edit.start(document)
		edit.Buffer.Place(caret, false)
	}
}

// stop drops the buffer, as no file is edited.
func (edit *Editing) stop() { edit.Buffer, edit.document, edit.onDisk = nil, nil, "" }

// colouredLine is a line of the buffer: as coloured last, or plain while its colours are not
// made again since it changed.
func (edit *Editing) colouredLine(index int) highlight.Line {
	if edit.colouredVersion == edit.Buffer.Version() && index < len(edit.coloured) {
		return edit.coloured[index]
	}
	plain := highlight.Uncoloured(edit.Buffer.Line(index))
	if index < len(edit.coloured) && edit.coloured[index].Text() == plain.Text() {
		return edit.coloured[index]
	}
	return plain
}

// Unsaved tells whether the file has edits not saved.
func (edit *Editing) Unsaved() bool { return edit.Buffer != nil && edit.Buffer.Modified() }

// EditedFrom is what the file was when the edits started from it, for saving over it safely.
func (edit *Editing) EditedFrom() document.Stamp { return edit.editedFrom }

// OnDisk is what happened on disk under the buffer since it was read: "", ChangedOnDisk or DeletedOnDisk.
func (edit *Editing) OnDisk() string { return edit.onDisk }

// SavedAt is when the file was saved last, zero for never.
func (edit *Editing) SavedAt() time.Time { return edit.savedAt }

// Saved records that the buffer was written: what it wrote, and the file's stamp now.
func (edit *Editing) Saved(content string, stamp document.Stamp) {
	edit.Buffer.MarkSaved()
	edit.editedFrom, edit.savedAt, edit.onDisk = stamp, time.Now(), ""
	if edit.document != nil {
		edit.document.Text, edit.document.Stamp = content, stamp
	}
}

// Discard drops the edits not saved, going back to the file as read.
func (edit *Editing) Discard() {
	if edit.document != nil {
		edit.start(edit.document)
	}
}

// Editable tells whether the file shown can be edited: whole, and read from disk as text.
func (view *Viewer) Editable() bool {
	return view.showing && view.Editing.Buffer != nil && view.Mode == FileView && !view.Formatted()
}

// Apply runs a change on the buffer, as a command of the window does (undo, paste…), then keeps
// the caret in sight when the change moved it or the text, and colours the file again once typing stops.
func (view *Viewer) Apply(change func(buffer *text.Buffer)) {
	if view.Editing.Buffer == nil {
		return
	}
	version, caret := view.Editing.Buffer.Version(), view.Editing.Buffer.Caret()
	change(view.Editing.Buffer)
	if view.Editing.onDisk == ChangedOnDisk && !view.Editing.Buffer.Modified() {
		view.Editing.keep(view.Editing.document) // no edits left to keep: the file as it is on disk now
		view.layOut()
	}
	// TypeText applies every frame: scroll only when something moved, not away from where the reader scrolled
	if view.Editing.Buffer.Caret() != caret || view.Editing.Buffer.Version() != version {
		view.code.reveal(&view.List, view.Editing.Buffer)
	}
	if view.Editing.Buffer.Version() != version {
		view.Editing.colourLater(view.models.Work, view.Reference.Path)
	}
}

// TypeText types what the keyboard typed in this frame into the file being edited: the
// characters, not the keys that move or delete, which are the editor's actions.
func (view *Viewer) TypeText(keys frame.Keys) {
	if keys.Command() || keys.TypedText() == "" {
		return // a key with Command types nothing, even where the system gives its character
	}
	view.Apply(func(buffer *text.Buffer) {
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

// colourLater colours the buffer again, as the file of path, on work once typing pauses; a newer
// edit replaces the waiting job.
func (edit *Editing) colourLater(work *work.Queue, path string) {
	buffer, content, version := edit.Buffer, edit.Buffer.Text(), edit.Buffer.Version()
	pause := edit.ColourPause
	work.Run("colour the file edited", func(stop context.Context) func() {
		if pause > 0 {
			select {
			case <-stop.Done():
				return nil
			case <-time.After(pause):
			}
		}
		lines := highlight.Lines(path, content)
		return func() {
			if edit.Buffer == buffer && buffer.Version() == version {
				edit.coloured, edit.colouredVersion = lines, version
			}
		}
	})
}
