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

// The first binding that applies takes the key, so an inner pane's comes before the window's.
func TestTheFirstBindingThatAppliesTakesTheKey(test *testing.T) {
	var ran string
	inner := counting("inner", &ran, Chord("Down"))
	outer := counting("outer", &ran, Chord("Down"))
	found, pressed := Pressed(pressing(input.KeyDown), []Binding{inner, outer}, false)
	if !pressed || found.ID != "inner" {
		test.Fatalf("Down ran %q, want inner", found.ID)
	}
	inner.Applies = func() bool { return false }
	if found, _ := Pressed(pressing(input.KeyDown), []Binding{inner, outer}, false); found.ID != "outer" {
		test.Errorf("with inner not applying, Down ran %q, want outer", found.ID)
	}
	found.Do()
	if ran != "inner" {
		test.Errorf("the action found ran %q", ran)
	}
}

// While a text has the keyboard, a key that types a character types it: an action on Space waits.
func TestWhileTypingAKeyThatTypesRunsNoAction(test *testing.T) {
	var ran string
	bindings := []Binding{counting("page-down", &ran, Chord("Space")), counting("save", &ran, Chord("Command+S"))}
	if _, pressed := Pressed(pressing(input.KeySpace), bindings, true); pressed {
		test.Error("Space ran an action while typing")
	}
	if _, pressed := Pressed(pressing(input.KeySpace), bindings, false); !pressed {
		test.Error("Space ran nothing while not typing")
	}
	if found, _ := Pressed(pressing(input.KeyControl, input.KeyS), bindings, true); found.ID != "save" {
		test.Errorf("⌘S while typing ran %q, want save", found.ID)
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
