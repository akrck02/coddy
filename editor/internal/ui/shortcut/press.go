package shortcut

import (
	"slices"

	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/go-renderer/input"
)

// Press is a combination of keys that runs an action: a key and the modifiers held with it.
type Press struct {
	Key     input.Key
	Command bool // with Command, or Control off a Mac
	Shift   bool
	Alt     bool // with Option (Alt off a Mac), as IntelliJ's ⌥F7
	// Repeats runs the action again while the key is held down, as moving through rows does
	Repeats bool
	// AnyModifiers runs the action whatever modifiers are held, as Esc does
	AnyModifiers bool
	// Twice runs the action when the key is pressed twice quickly, as IntelliJ's double Shift
	Twice bool
}

// Chord is the press a text names, as a profile writes it ("Command+Shift+F"). A text that names
// no keys is a press that runs nothing.
func Chord(text string) Press {
	press, err := Parse(text)
	if err != nil {
		return Press{} // KeyUnknown, which no frame presses
	}
	return press
}

// Repeating is the press, run again while its key is held down.
func (press Press) Repeating() Press {
	press.Repeats = true
	return press
}

// WithAnyModifiers is the press, run whatever modifiers are held.
func (press Press) WithAnyModifiers() Press {
	press.AnyModifiers = true
	return press
}

// Matches tells whether the frame pressed this key with exactly its modifiers, so F7 is not ⇧F7.
func (press Press) Matches(keys frame.Keys) bool {
	if press.Key == input.KeyUnknown {
		return false
	}
	if press.Twice {
		return keys.PressedTwice(press.Key)
	}
	pressed := keys.Pressed(press.Key)
	if press.Repeats {
		pressed = keys.Typed(press.Key)
	}
	return pressed && (press.AnyModifiers || press.modifiersHeld(keys))
}

// modifiersHeld tells whether the modifiers held are this press's, and no others.
func (press Press) modifiersHeld(keys frame.Keys) bool {
	return keys.Command() == press.Command && keys.Alt() == press.Alt && keys.Shift() == press.Shift
}

// typingKeys are the keys besides the letters and the digits that put a character in a text.
var typingKeys = []input.Key{input.KeySpace, input.KeyPlus, input.KeyMinus, input.KeyLeftBracket,
	input.KeyRightBracket, input.KeyComma, input.KeyPeriod}

// Types tells whether the press puts a character in a text: a letter, a digit, a sign or Space,
// alone or with Shift.
func (press Press) Types() bool {
	if press.Command || press.Alt || press.Twice {
		return false
	}
	letter := press.Key >= input.KeyA && press.Key <= input.KeyZ
	digit := press.Key >= input.Key0 && press.Key <= input.Key9
	return letter || digit || slices.Contains(typingKeys, press.Key)
}
