// Package action is what Coddy can do: save a file, open a folder, go to the next change. An
// action is one thing, with a name and a description, that does its work when it can. It knows
// nothing of how it is asked for: a key, a button, a menu item, a plugin or a test all ask for
// the same action, so they do the same thing, and the program is the actions it is made of.
package action

// Action is one thing Coddy can do: its ID, what a person reads of it, when it can and what it
// does.
type Action struct {
	// ID names the action wherever it is asked for, a profile of keys or a button: it stays when
	// the description changes
	ID          string
	Description string
	// Icon is the name of the icon that stands for it, where it is shown with one
	Icon string
	// Applies tells whether the action can act now: a file is open, its mode is on. Nil is always.
	Applies func() bool
	Do      func()
}

// Can tells whether the action can act now: it does something, and it applies.
func (action Action) Can() bool {
	return action.Do != nil && (action.Applies == nil || action.Applies())
}

// Run does the action when it can, and tells whether it did.
func (action Action) Run() bool {
	if !action.Can() {
		return false
	}
	action.Do()
	return true
}
