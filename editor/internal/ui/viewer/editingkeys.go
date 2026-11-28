package viewer

import (
	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
)

// caretMove is a way the keys move the caret while a file is edited: by a motion of the text,
// or by pages when pages is not 0. With Shift, each one selects as it moves.
type caretMove struct {
	id, description, icon string
	keys                  []string
	motion                text.Motion
	pages                 int
}

// caretMoves are the moves of the caret, as most editors have them: Alt goes by words, Command to
// the ends.
var caretMoves = []caretMove{
	{id: "left", description: "a character left", icon: "arrow-left", keys: []string{"Left"}, motion: text.Left},
	{id: "right", description: "a character right", icon: "arrow-right", keys: []string{"Right"}, motion: text.Right},
	{id: "up", description: "a line up", icon: "arrow-up", keys: []string{"Up"}, motion: text.Up},
	{id: "down", description: "a line down", icon: "arrow-down", keys: []string{"Down"}, motion: text.Down},
	{id: "word-left", description: "a word left", icon: "chevron-left", keys: []string{"Alt+Left"}, motion: text.WordLeft},
	{id: "word-right", description: "a word right", icon: "chevron-right", keys: []string{"Alt+Right"}, motion: text.WordRight},
	{id: "line-start", description: "to the start of the line", icon: "arrow-left-to-line", keys: []string{"Command+Left", "Home"}, motion: text.LineStart},
	{id: "line-end", description: "to the end of the line", icon: "arrow-right-to-line", keys: []string{"Command+Right", "End"}, motion: text.LineEnd},
	{id: "file-start", description: "to the start of the file", icon: "arrow-up-to-line", keys: []string{"Command+Up"}, motion: text.TextStart},
	{id: "file-end", description: "to the end of the file", icon: "arrow-down-to-line", keys: []string{"Command+Down"}, motion: text.TextEnd},
	{id: "page-up", description: "a page up", icon: "chevrons-up", keys: []string{"PageUp"}, pages: -1},
	{id: "page-down", description: "a page down", icon: "chevrons-down", keys: []string{"PageDown"}, pages: 1},
}

// CaretBindings are the keys that move the caret while a file is edited, and with Shift select
// as they move.
func (view *Viewer) CaretBindings(window Window) []shortcut.Binding {
	var actions []shortcut.Binding
	for _, move := range caretMoves {
		actions = append(actions, view.caretAction(window, move, false), view.caretAction(window, move, true))
	}
	return actions
}

// EditingBindings are the keys that change a file being edited: those that delete, break a line
// and indent. Typing the characters is not an action: TypeText does it with what no action took.
func (view *Viewer) EditingBindings(window Window) []shortcut.Binding {
	edit := func(change func(buffer *text.Buffer)) func() {
		return func() { view.Apply(window, change) }
	}
	return []shortcut.Binding{
		{Action: action.Action{ID: "delete-before", Icon: "delete", Description: "Delete the character before the caret",
			Do: edit(func(buffer *text.Buffer) { buffer.Backspace() })}, Keys: repeating("Backspace", "Shift+Backspace")},
		{Action: action.Action{ID: "delete-word-before", Icon: "delete", Description: "Delete the word before the caret",
			Do: edit(func(buffer *text.Buffer) { buffer.BackspaceWord() })}, Keys: repeating("Alt+Backspace")},
		{Action: action.Action{ID: "delete-after", Icon: "eraser", Description: "Delete the character after the caret",
			Do: edit(func(buffer *text.Buffer) { buffer.Delete() })}, Keys: repeating("Delete")},
		{Action: action.Action{ID: "new-line", Icon: "corner-down-left", Description: "Break the line, keeping its indentation",
			Do: edit(func(buffer *text.Buffer) { buffer.Insert("\n" + indentBefore(buffer)) })}, Keys: repeating("Enter", "Shift+Enter")},
		{Action: action.Action{ID: "indent", Icon: "indent-increase", Description: "Indent, as the file is indented",
			Do: edit(func(buffer *text.Buffer) { buffer.Insert(view.indent) })}, Keys: repeating("Tab")},
	}
}

// caretAction is the action of a move of the caret, or of selecting as it moves.
func (view *Viewer) caretAction(window Window, move caretMove, selecting bool) shortcut.Binding {
	action := shortcut.Binding{Action: action.Action{ID: "move-" + move.id, Icon: move.icon, Description: "Move the caret " + move.description}}
	keys := move.keys
	if selecting {
		action.ID, action.Description = "select-"+move.id, "Select "+move.description
		keys = make([]string, len(move.keys))
		for index, chord := range move.keys {
			keys[index] = "Shift+" + chord
		}
	}
	action.Keys = repeating(keys...)
	action.Do = func() {
		view.Apply(window, func(buffer *text.Buffer) {
			if move.pages != 0 {
				buffer.MoveLines(move.pages*view.List.PageRows(), selecting)
				return
			}
			buffer.Move(move.motion, selecting)
		})
	}
	return action
}

// repeating are the presses chords name, each run again while its key is held, as typing is.
func repeating(chords ...string) []shortcut.Press {
	presses := make([]shortcut.Press, len(chords))
	for index, chord := range chords {
		presses[index] = shortcut.Chord(chord).Repeating()
	}
	return presses
}
