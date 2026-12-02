// Package frame answers what the person did in one frame: the keys pressed, typed and held, the
// clicks and the wheel. It knows nothing of panes or files, so the shortcuts can read it alone.
package frame

import (
	"github.com/akrck02/go-renderer/draw2d"
	"github.com/akrck02/go-renderer/input"
	ui "github.com/akrck02/go-ui"
)

// Keys answers what the keyboard and mouse did in this frame; with no input yet it answers no.
type Keys struct {
	state *input.State
}

// KeysOf answers for the input of one frame; nil is a frame with no input yet.
func KeysOf(state *input.State) Keys { return Keys{state: state} }

// Pressed tells whether a key went down in this frame.
func (keys Keys) Pressed(key input.Key) bool { return keys.state != nil && keys.state.Pressed(key) }

// PressedTwice is pressed a second time in a row, quickly, with no other key between.
func (keys Keys) PressedTwice(key input.Key) bool {
	return keys.state != nil && keys.state.PressedTwice(key)
}

// Typed is pressed, and again while the key is held down: for moving through rows.
func (keys Keys) Typed(key input.Key) bool { return keys.state != nil && keys.state.Typed(key) }

// Down tells whether a key is held down.
func (keys Keys) Down(key input.Key) bool { return keys.state != nil && keys.state.Down(key) }

// Command tells whether the Command key (or Control, off a Mac) is held.
func (keys Keys) Command() bool { return keys.Down(input.KeySuper) || keys.Down(input.KeyControl) }

// Shift tells whether Shift is held.
func (keys Keys) Shift() bool { return keys.Down(input.KeyShift) }

// Alt tells whether Alt (Option on a Mac) is held.
func (keys Keys) Alt() bool { return keys.Down(input.KeyAlt) }

// Clicked tells whether the left button was pressed in this frame.
func (keys Keys) Clicked() bool {
	return keys.state != nil && keys.state.ButtonPressed(input.MouseLeft)
}

// Clicks says which click of a run a click was: 1, 2 for a double click, 3 for a triple one.
func (keys Keys) Clicks() int {
	if keys.state == nil {
		return 0
	}
	return keys.state.Clicks(input.MouseLeft)
}

// Holding tells whether the left button is held down, as while dragging.
func (keys Keys) Holding() bool { return keys.state != nil && keys.state.Button(input.MouseLeft) }

// Wheel is how far the wheel or trackpad scrolled in this frame, sideways and up or down; Shift
// turns a mouse wheel sideways.
func (keys Keys) Wheel() (horizontal, vertical float32) {
	if keys.state == nil {
		return 0, 0
	}
	horizontal, vertical = float32(keys.state.ScrollDeltaX), float32(keys.state.ScrollDelta)
	if keys.Shift() && horizontal == 0 {
		horizontal, vertical = vertical, 0 // a mouse wheel with Shift scrolls sideways
	}
	return horizontal, vertical
}

// TypedText is the characters typed in this frame, in order.
func (keys Keys) TypedText() string {
	if keys.state == nil {
		return ""
	}
	return keys.state.TypedText()
}

// Tap keeps the frame's input for a program's own keys: Go UI hands its driver the input before
// the interface runs, the only place a window.Run program can see the keys.
type Tap struct {
	state *input.State
}

// Drive keeps the frame's input.
func (tap *Tap) Drive(state *input.State, context *ui.Context) { tap.state = state }

// Show draws nothing: the tap only listens.
func (tap *Tap) Show(drawing *draw2d.List) {}

// Keys answers for the input of the frame kept.
func (tap *Tap) Keys() Keys { return KeysOf(tap.state) }

// State is the frame's input kept, nil before the first frame, such as for a test's own clipboard.
func (tap *Tap) State() *input.State { return tap.state }
