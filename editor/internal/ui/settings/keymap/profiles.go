package keymap

import (
	"errors"
	"strings"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut/keyprofile"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// naming is what the sheet that names a profile does: nothing while it is closed.
type naming int

const (
	notNaming naming = iota
	namingNew
	renaming
)

// buildProfiles is the card of profiles, with the buttons that make, rename and delete one.
func (editor *Editor) buildProfiles(context *ui.Context, editable bool) {
	palette := context.Theme
	card := ui.Look{Fill: palette.Sunken, Radius: 10}
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.Pad(16), Gap: 12}, card, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 8, AlignY: ui.Center}, func() {
			context.IconSized("keyboard", keyIconSize, palette.InkSoft)
			context.Text("Profile", ui.TextStyle{Weight: draw2d.Bold})
			context.Box(ui.Layout{Width: ui.Grow(), Gap: 6, Wrap: true, Padding: ui.Padding{Left: 8}}, func() {
				for _, name := range editor.keymap.Names() {
					look := ui.ChipLook{Fill: palette.Surface, Ink: palette.InkSoft}
					if name == editor.keymap.Chosen() {
						look = ui.ChipLook{Fill: palette.PrimaryTint, Ink: palette.Primary}
					}
					if context.Chip("", name, look) {
						editor.stopRecording()
						editor.keymap.Choose(name)
					}
				}
			})
			if context.ToolButton("plus", "New profile", "Make a profile, a copy of this one", false) {
				editor.openNaming(namingNew, "")
			}
			if editable && context.ToolButton("pencil", "", "Rename this profile", false) {
				editor.openNaming(renaming, editor.keymap.Chosen())
			}
			if editable && context.ToolButton("trash-2", "", "Delete this profile", false) {
				editor.stopRecording()
				editor.problem = problemWords(editor.keymap.Remove())
			}
		})
		hint := "Click a key, then press the new one; Esc stops. A key that types a letter needs " + modifiers() + "."
		if !editable {
			hint = "Coddy's own keys stay as they are: make a new profile to change them."
		}
		context.Text(hint, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft})
	})
}

// openNaming opens the sheet that names a profile, with a name to start from.
func (editor *Editor) openNaming(what naming, name string) {
	editor.stopRecording()
	editor.naming, editor.name, editor.nameProblem = what, name, ""
}

// Naming tells whether the sheet that names a profile is open: Esc is then the sheet's.
func (editor *Editor) Naming() bool { return editor.naming != notNaming }

// BuildNaming is the sheet that names a new profile, or the one chosen, when it is open.
func (editor *Editor) BuildNaming(context *ui.Context) {
	if editor.naming == notNaming {
		return
	}
	title, button := "New profile", "Create"
	if editor.naming == renaming {
		title, button = "Rename the profile", "Rename"
	}
	done := false
	dismissed := context.Sheet(title, ui.SheetOptions{Width: ui.Fixed(profileSheetWidth)}, func() {
		palette := context.Theme
		if editor.naming == namingNew {
			context.Text("It starts as a copy of "+editor.keymap.Chosen()+".", ui.TextStyle{Color: palette.InkSoft})
		}
		submitted := context.EntryField("Profile name", &editor.name, ui.TextFieldOptions{Placeholder: "The profile's name"})
		if editor.nameProblem != "" {
			context.Text(editor.nameProblem, ui.TextStyle{Size: palette.SmallTextSize, Color: controls.WarningInk})
		}
		context.Box(ui.Layout{Width: ui.Grow(), Padding: ui.Padding{Top: 8}}, func() {
			context.Spacer()
			if context.PrimaryButton(button) || submitted {
				done = editor.saveName()
			}
		})
	})
	if dismissed || done {
		editor.naming = notNaming
	}
}

// saveName makes or renames the profile with the name typed, and tells whether it could.
func (editor *Editor) saveName() bool {
	name := strings.TrimSpace(editor.name)
	err := editor.keymap.New(name)
	if editor.naming == renaming {
		err = editor.keymap.Rename(name)
	}
	editor.nameProblem = problemWords(err)
	return err == nil
}

// problemWords say why a change of keys was refused, "" when it was not.
func problemWords(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, keyprofile.BadName):
		return "That name is taken, empty, or has a slash: choose another"
	case errors.Is(err, shortcut.NotAChord):
		return "Those keys cannot run an action"
	default:
		return "The profile could not be saved in " + keyprofile.Folder()
	}
}
