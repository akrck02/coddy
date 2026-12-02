package pane

import "github.com/akrck02/coddy/editor/internal/ui/shortcut"

// Focus is the pane the keyboard is in.
type Focus int

const (
	// SidebarFocus is the keyboard in the sidebar, where the window starts.
	SidebarFocus Focus = iota
	// ViewerFocus is the keyboard in the viewer.
	ViewerFocus
)

// Keyboard is where the keyboard goes: the pane it is in, whether a dialog over the window takes
// it first, whether files may be edited, and the keys of each action. The window keeps one, and
// every pane reads and moves it through Models.
type Keyboard struct {
	Focus Focus
	// ReadOnly turns editing off for every file.
	ReadOnly bool
	// Covered tells whether a dialog or the finder is over the window, taking the input.
	Covered func() bool
	// Binding is the action of an id, with the keys of the profile chosen.
	Binding func(id string) shortcut.Binding
}

// Toggle moves the keyboard to the other pane: from the sidebar to the viewer while a file is
// open, else to the sidebar.
func (keyboard *Keyboard) Toggle(fileOpen bool) {
	if keyboard.Focus == SidebarFocus && fileOpen {
		keyboard.Focus = ViewerFocus
		return
	}
	keyboard.Focus = SidebarFocus
}

// Types tells whether what is typed goes into the file open: the viewer has the keyboard, editing
// is on, and the file open can be edited.
func (keyboard *Keyboard) Types(editable bool) bool {
	return !keyboard.ReadOnly && keyboard.Focus == ViewerFocus && editable
}
