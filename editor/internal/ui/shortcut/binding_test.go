package shortcut

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/go-renderer/input"
)

// counting is a binding whose action tells, in ran, whether it ran.
func counting(id string, ran *string, keys ...Press) Binding {
	return Binding{Action: action.Action{ID: id, Do: func() { *ran = id }}, Keys: keys}
}

func TestWhileTypingAKeyThatTypesIsNotPressedForABinding(test *testing.T) {
	var ran string
	pageDown, save := counting("page-down", &ran, Chord("Space")), counting("save", &ran, Chord("Command+S"))
	if pageDown.pressedBy(pressing(input.KeySpace), true) {
		test.Error("Space pressed page-down while typing")
	}
	if !pageDown.pressedBy(pressing(input.KeySpace), false) {
		test.Error("Space did not press page-down while not typing")
	}
	if !save.pressedBy(pressing(input.KeyControl, input.KeyS), true) {
		test.Error("⌘S while typing did not press save")
	}
}

// A button names the key a profile gave the action, or only the action when no key asks for it.
func TestABindingsTipNamesItsKey(test *testing.T) {
	var ran string
	settings := counting("show-settings", &ran, Chord("Command+,"))
	settings.Description = "Settings"
	if tip := settings.Tip(); tip != "Settings (⌘,)" {
		test.Errorf("the tip is %q", tip)
	}
	settings.Keys = nil
	if tip := settings.Tip(); tip != "Settings" {
		test.Errorf("with no key, the tip is %q", tip)
	}
}
