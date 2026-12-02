package viewer

import (
	"time"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// caretMove moves the caret by a motion of the text, or by pages when pages is not 0.
type caretMove struct {
	id, description, icon string
	keys                  []string
	motion                text.Motion
	pages                 int
}

// caretMoves are the caret's moves, as most editors have them: Alt by words, Command to the ends.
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

// CaretBindings are the keys that move the caret while a file is edited, selecting with Shift.
func (view *Viewer) CaretBindings() []shortcut.Binding {
	var actions []shortcut.Binding
	for _, move := range caretMoves {
		actions = append(actions, caretAction(move, false, view.Apply, view.List.PageRows), caretAction(move, true, view.Apply, view.List.PageRows))
	}
	return actions
}

// EditingBindings are the keys that change a file being edited: those that delete, break a line
// and indent. Typing the characters is not an action: TypeText does it with what no action took.
func (view *Viewer) EditingBindings() []shortcut.Binding {
	edit := func(change func(buffer *text.Buffer)) func() {
		return func() { view.Apply(change) }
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
			Do: edit(func(buffer *text.Buffer) { buffer.Insert(view.Editing.indent) })}, Keys: repeating("Tab")},
	}
}

// caretAction is the action of a move of the caret, or of selecting as it moves, which apply
// runs on the buffer; a page is pageRows lines.
func caretAction(move caretMove, selecting bool, apply func(change func(buffer *text.Buffer)), pageRows func() int) shortcut.Binding {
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
		apply(func(buffer *text.Buffer) {
			if move.pages != 0 {
				buffer.MoveLines(move.pages*pageRows(), selecting)
				return
			}
			buffer.Move(move.motion, selecting)
		})
	}
	return action
}

// repeating are the presses of chords, each run again while its key is held.
func repeating(chords ...string) []shortcut.Press {
	presses := make([]shortcut.Press, len(chords))
	for index, chord := range chords {
		presses[index] = shortcut.Chord(chord).Repeating()
	}
	return presses
}

// revealCaret scrolls as little as possible to show the caret, a few characters in from the side.
func (view *Viewer) revealCaret() {
	caret := view.Editing.Buffer.Caret()
	view.List.Reveal(caret.Line)
	if view.font.charWidth <= 0 || view.codeWidth <= 0 {
		return
	}
	x := float32(highlight.Column(view.Editing.Buffer.Line(caret.Line), caret.Column)) * view.font.charWidth
	margin := view.font.charWidth * sidewaysCharacters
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
	line = max(min(line, view.Editing.Buffer.LineCount()-1), 0)
	place := (x - view.codeLeft + view.List.OffsetX) / max(view.font.charWidth, 1)
	return text.Position{Line: line, Column: highlight.CharacterAt(view.Editing.Buffer.Line(line), place)}
}

// followPointer places the caret on a click, selects a word on a double click, and selects on drag.
func (view *Viewer) followPointer(keys frame.Keys, x, y float32, clicked bool) {
	switch {
	case clicked && x >= view.codeLeft:
		position := view.positionAt(x, y)
		if keys.Clicks() == 2 {
			view.Editing.Buffer.SelectWord(position)
		} else {
			view.Editing.Buffer.Place(position, keys.Shift())
		}
		view.selecting = true
	case view.selecting && keys.Holding():
		view.Editing.Buffer.Place(view.positionAt(x, y), true)
		view.revealCaret()
	default:
		view.selecting = false
	}
}

// selection paints the part of a line the buffer's selection covers, past its end when it goes on.
func (painter painting) selection(buffer *text.Buffer, index int, top float32) {
	start, end, selected := buffer.Selection()
	if !selected || index < start.Line || index > end.Line {
		return
	}
	line := buffer.Line(index)
	from, to := 0, highlight.Column(line, len([]rune(line)))
	if index == start.Line {
		from = highlight.Column(line, start.Column)
	}
	area := painter.columnsArea(from, to, top, 0)
	if index == end.Line {
		area.Width = float32(highlight.Column(line, end.Column)-from) * painter.font.charWidth
	} else {
		area.Width += painter.font.charWidth / 2 // the line break selected
	}
	painter.drawing.PushClip(painter.codeArea)
	painter.drawing.Rectangle(area, 0, painter.context.Theme.Selection, draw2d.Color{}, 0)
	painter.drawing.PopClip()
}

// caret paints the buffer's caret on its line, as a thin bar before the character it stands at.
func (painter painting) caret(buffer *text.Buffer, index int, top float32) {
	caret := buffer.Caret()
	if caret.Line != index {
		return
	}
	column := highlight.Column(buffer.Line(index), caret.Column)
	x := painter.codeArea.X + float32(column)*painter.font.charWidth - painter.list.OffsetX
	if x < painter.codeArea.X-1 || x > painter.codeArea.Right() {
		return
	}
	bar := draw2d.Rectangle{X: x - 1, Y: top + 2, Width: 2, Height: painter.list.RowHeight - 4}
	painter.drawing.Rectangle(bar, 0, painter.context.Theme.Primary, draw2d.Color{}, 0)
}

// hoverPause is how long the pointer rests on a name before its type and documentation are asked.
const hoverPause = 500 * time.Millisecond

// hover is the pointer resting on the code: where, since when, and whether the window was asked.
type hover struct {
	place Place
	since time.Time
	on    bool
	asked bool
}

// hoverAt asks the window about the name under a resting pointer, and tells it when it leaves.
func (view *Viewer) hoverAt(context *ui.Context, window Window, x, y float32) {
	navigator := view.Navigator
	if navigator == nil {
		return
	}
	place, found := view.placeAt(x, y)
	found = found && view.List.Area.Contains(x, y) && !view.models.Keys.Holding()
	view.hover.follow(context, navigator, place, found, view.HoverPause)
}

// follow moves the hover to a place, or off the code, and asks about its name once it rested a pause.
func (rest *hover) follow(context *ui.Context, navigator Navigator, place Place, found bool, pause time.Duration) {
	if !found || !rest.on || place != rest.place {
		if rest.asked {
			navigator.Hover(rest.place, false)
		}
		*rest = hover{place: place, since: time.Now(), on: found}
	}
	if !rest.on || rest.asked {
		return
	}
	if waited := time.Since(rest.since); waited < pause {
		context.RequestFrame(pause - waited) // a window that draws on demand wakes to ask
		return
	}
	rest.asked = true
	navigator.Hover(place, true)
}
