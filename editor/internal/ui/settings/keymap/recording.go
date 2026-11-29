package keymap

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	ui "github.com/akrck02/go-ui"
)

// Recording tells whether the keys section waits for the keys of an action.
func (editor *Editor) Recording() bool { return editor.recording != "" }

// buildWaiting is the line under an action being recorded: why the keys were refused, or which
// action they would take from.
func (editor *Editor) buildWaiting(context *ui.Context) {
	palette := context.Theme
	if editor.conflict == "" {
		if editor.problem != "" {
			context.Text(editor.problem, ui.TextStyle{Size: palette.SmallTextSize, Color: controls.WarningInk})
		}
		return
	}
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 8, AlignY: ui.Center, Padding: ui.Padding{Left: keyIconSize + 12}}, func() {
		context.IconSized("triangle-alert", keyIconSize, controls.WarningInk)
		context.Text(shortcut.Label(editor.pending)+" runs “"+editor.conflict+"”: it would lose it",
			ui.TextStyle{Size: palette.SmallTextSize, Color: controls.WarningInk})
		context.Spacer()
		if context.FlatButton("Cancel") {
			editor.stopRecording()
		}
		if context.PrimaryButton("Use it") {
			id, slot, press := editor.recording, editor.slot, editor.pending
			editor.stopRecording()
			editor.problem = problemWords(editor.keymap.ChangeKey(id, slot, press))
		}
	})
}

// record reads the keys pressed for the action being changed: Esc stops, a chord that could be
// typed by mistake is refused, and one that runs another action waits for an answer.
func (editor *Editor) record(keys frame.Keys) {
	press, found := shortcut.Recorded(keys)
	if !found {
		return
	}
	if shortcut.Text(press) == "Esc" { // Esc alone stops; with a modifier it is a chord
		editor.stopRecording()
		return
	}
	if !shortcut.Safe(press) {
		editor.problem = controls.KeyCapWords(shortcut.Label(press)) + " would type: hold " + modifiers() + " with it, or use a function key"
		return
	}
	if conflict := editor.keymap.Conflict(editor.recording, press); conflict != "" {
		editor.pending, editor.conflict = press, conflict
		return
	}
	id, slot := editor.recording, editor.slot
	editor.stopRecording()
	editor.problem = problemWords(editor.keymap.ChangeKey(id, slot, press))
}

// stopRecording forgets the key being changed and what waited on it.
func (editor *Editor) stopRecording() {
	editor.recording, editor.slot, editor.pending, editor.conflict, editor.problem = "", 0, shortcut.Press{}, "", ""
}
