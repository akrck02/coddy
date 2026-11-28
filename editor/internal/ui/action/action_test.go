package action

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/go-renderer/input"
	ui "github.com/akrck02/go-ui"
)

// pressing is the input of a frame where the keys were pressed, in order, and held.
func pressing(keys ...input.Key) pane.Keys {
	state := input.NewState()
	for _, key := range keys {
		state.Feed().SetKey(key, true)
	}
	return pane.KeysOf(state)
}

// counting is an action that tells, in ran, whether it ran.
func counting(id string, ran *string, keys ...shortcut.Press) Action {
	return Action{ID: id, Keys: keys, Do: func(*ui.Context) { *ran = id }}
}

// The first action that applies takes the key, so an inner pane's comes before the window's.
func TestTheFirstActionThatAppliesTakesTheKey(test *testing.T) {
	var ran string
	inner := counting("inner", &ran, shortcut.Chord("Down"))
	outer := counting("outer", &ran, shortcut.Chord("Down"))
	found, pressed := Pressed(pressing(input.KeyDown), []Action{inner, outer}, false)
	if !pressed || found.ID != "inner" {
		test.Fatalf("Down ran %q, want inner", found.ID)
	}
	inner.Applies = func() bool { return false }
	if found, _ := Pressed(pressing(input.KeyDown), []Action{inner, outer}, false); found.ID != "outer" {
		test.Errorf("with inner not applying, Down ran %q, want outer", found.ID)
	}
	found.Do(nil)
	if ran != "inner" {
		test.Errorf("the action found ran %q", ran)
	}
}

// While a text has the keyboard, a key that types a character types it: an action on Space waits.
func TestWhileTypingAKeyThatTypesRunsNoAction(test *testing.T) {
	var ran string
	actions := []Action{counting("page-down", &ran, shortcut.Chord("Space")), counting("save", &ran, shortcut.Chord("Command+S"))}
	if _, pressed := Pressed(pressing(input.KeySpace), actions, true); pressed {
		test.Error("Space ran an action while typing")
	}
	if _, pressed := Pressed(pressing(input.KeySpace), actions, false); !pressed {
		test.Error("Space ran nothing while not typing")
	}
	if found, _ := Pressed(pressing(input.KeyControl, input.KeyS), actions, true); found.ID != "save" {
		test.Errorf("⌘S while typing ran %q, want save", found.ID)
	}
}

// A button and a menu name the key a profile gave the action, and run nothing that cannot act.
func TestAnActionSaysItsKeyAndRunsOnlyWhenItCan(test *testing.T) {
	var ran string
	settings := counting("show-settings", &ran, shortcut.Chord("Command+,"))
	settings.Description = "The settings"
	if tip := settings.Tip(); tip != "The settings (⌘,)" {
		test.Errorf("the tip is %q", tip)
	}
	settings.Keys = nil
	if tip := settings.Tip(); tip != "The settings" {
		test.Errorf("with no key, the tip is %q", tip)
	}
	settings.Applies = func() bool { return false }
	if settings.Run(nil) || ran != "" {
		test.Error("an action that does not apply ran")
	}
	if (Action{ID: "nothing"}).Run(nil) {
		test.Error("an action that does nothing ran")
	}
}
