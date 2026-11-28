package shortcut

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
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

// action is an action of the keys that tells, in ran, whether it ran.
func action(id string, ran *string, keys ...Press) Action {
	return Action{ID: id, Keys: keys, Do: func(*ui.Context) { *ran = id }}
}

// A key with a modifier is another key: F7 does not run what ⇧F7 does, nor ⇧F7 what F7 does.
func TestAPressMatchesOnlyWithExactlyItsModifiers(test *testing.T) {
	cases := []struct {
		chord string
		keys  []input.Key
		want  bool
	}{
		{"F7", []input.Key{input.KeyF7}, true},
		{"F7", []input.Key{input.KeyShift, input.KeyF7}, false},
		{"Shift+F7", []input.Key{input.KeyF7}, false},
		{"Shift+F7", []input.Key{input.KeyShift, input.KeyF7}, true},
		{"Command+B", []input.Key{input.KeyControl, input.KeyB}, true},
		{"Command+B", []input.Key{input.KeyControl, input.KeyAlt, input.KeyB}, false},
	}
	for _, each := range cases {
		if got := Chord(each.chord).Matches(pressing(each.keys...)); got != each.want {
			test.Errorf("%s with %v pressed matches %v, want %v", each.chord, each.keys, got, each.want)
		}
	}
	if !Chord("Esc").WithAnyModifiers().Matches(pressing(input.KeyControl, input.KeyEscape)) {
		test.Error("Esc, with any modifiers, did not answer with Control held")
	}
}

// A text that names no keys is declared by mistake: it runs nothing rather than something else.
func TestAChordThatNamesNoKeysRunsNothing(test *testing.T) {
	if press := Chord("Command+Nothing"); press.Key != input.KeyUnknown || press.Matches(pressing(input.KeyControl)) {
		test.Errorf("a chord of no keys is %+v, and runs", press)
	}
}

// The first action that applies takes the key, so an inner pane's comes before the window's.
func TestTheFirstActionThatAppliesTakesTheKey(test *testing.T) {
	var ran string
	inner := action("inner", &ran, Chord("Down"))
	outer := action("outer", &ran, Chord("Down"))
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
	actions := []Action{action("page-down", &ran, Chord("Space")), action("save", &ran, Chord("Command+S"))}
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
