package settings

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	ui "github.com/akrck02/go-ui"
)

// Recording tells whether the keys screen waits for the keys of an action: the window then runs
// none of its commands, so the keys pressed are recorded, not run.
func (screen *Screen) Recording() bool { return screen.Open && screen.keys.recording != "" }

// buildWaiting is the line under an action being recorded: why the keys were refused, or which
// action they would take from.
func (editor *keysEditor) buildWaiting(context *ui.Context, window Window) {
	palette := context.Theme
	if editor.conflict == "" {
		if editor.problem != "" {
			context.Text(editor.problem, ui.TextStyle{Size: palette.SmallTextSize, Color: warningInk})
		}
		return
	}
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 8, AlignY: ui.Center, Padding: ui.Padding{Left: keyIconSize + 12}}, func() {
		context.IconSized("triangle-alert", keyIconSize, warningInk)
		context.Text(shortcut.Label(editor.pending)+" runs “"+editor.conflict+"”: it would lose it",
			ui.TextStyle{Size: palette.SmallTextSize, Color: warningInk})
		context.Spacer()
		if context.FlatButton("Cancel") {
			editor.stopRecording()
		}
		if context.PrimaryButton("Use it") {
			id, slot, press := editor.recording, editor.slot, editor.pending
			editor.stopRecording()
			editor.problem = problemWords(window.SetKey(id, slot, press))
		}
	})
}

// record reads the keys pressed for the action being changed: Esc stops, a chord that could be
// typed by mistake is refused, and one that runs another action waits for an answer.
func (editor *keysEditor) record(window Window) {
	press, found := shortcut.Recorded(window.Keys())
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
	if conflict := window.KeyConflict(editor.recording, press); conflict != "" {
		editor.pending, editor.conflict = press, conflict
		return
	}
	id, slot := editor.recording, editor.slot
	editor.stopRecording()
	editor.problem = problemWords(window.SetKey(id, slot, press))
}

// stopRecording forgets the key being changed and what waited on it.
func (editor *keysEditor) stopRecording() {
	editor.recording, editor.slot, editor.pending, editor.conflict, editor.problem = "", 0, shortcut.Press{}, "", ""
}
