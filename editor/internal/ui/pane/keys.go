// Package pane holds what every pane of the reader shares: the keys of the frame, and a list of rows
// that scrolls from the keyboard as well as by hand.
package pane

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

func (keys Keys) Pressed(key input.Key) bool { return keys.state != nil && keys.state.Pressed(key) }

// PressedTwice is pressed a second time in a row, quickly, with no other key between.
func (keys Keys) PressedTwice(key input.Key) bool {
	return keys.state != nil && keys.state.PressedTwice(key)
}

// Typed is pressed, and again while the key is held down: for moving through rows.
func (keys Keys) Typed(key input.Key) bool { return keys.state != nil && keys.state.Typed(key) }

func (keys Keys) Down(key input.Key) bool { return keys.state != nil && keys.state.Down(key) }

// Command tells whether the Command key (or Control, off a Mac) is held.
func (keys Keys) Command() bool { return keys.Down(input.KeySuper) || keys.Down(input.KeyControl) }

func (keys Keys) Shift() bool { return keys.Down(input.KeyShift) }

// Alt tells whether Alt (Option on a Mac) is held.
func (keys Keys) Alt() bool { return keys.Down(input.KeyAlt) }

// Plain is a key pressed with no Command, Control or Alt: a one-letter shortcut.
func (keys Keys) Plain(key input.Key) bool {
	return keys.Pressed(key) && !keys.Command() && !keys.Down(input.KeyAlt)
}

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

func (keys Keys) Holding() bool { return keys.state != nil && keys.state.Button(input.MouseLeft) }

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

func (keys Keys) TypedText() string {
	if keys.state == nil {
		return ""
	}
	return keys.state.TypedText()
}

// Tap keeps the frame's input for a program's own keys and painted views. Go UI's window hands
// its driver the input state before the interface runs, and that is the only place a program
// built with window.Run can see the keys itself.
type Tap struct {
	state *input.State
}

// Drive keeps the frame's input.
func (tap *Tap) Drive(state *input.State, context *ui.Context) { tap.state = state }

// Show draws nothing: the tap only listens.
func (tap *Tap) Show(drawing *draw2d.List) {}

// Keys answers for the input of the frame kept.
func (tap *Tap) Keys() Keys { return KeysOf(tap.state) }

// State is the frame's input kept, nil before the first frame: a program sets what it holds
// through it, as a test gives it a clipboard of its own.
func (tap *Tap) State() *input.State { return tap.state }
