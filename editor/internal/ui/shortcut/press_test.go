package shortcut

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/go-renderer/input"
)

// pressing is the input of a frame where the keys were pressed, in order, and held.
func pressing(keys ...input.Key) pane.Keys {
	state := input.NewState()
	for _, key := range keys {
		state.Feed().SetKey(key, true)
	}
	return pane.KeysOf(state)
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
