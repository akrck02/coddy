// Package action is what Coddy can do: save a file, open a folder, go to the next change. A key,
// a button, a menu, a plugin or a test all ask for the same action, so they do the same thing.
package action

// Action is one thing Coddy can do.
type Action struct {
	// ID names the action in key profiles and buttons; it stays when the description changes
	ID          string
	Description string
	Icon        string
	// Applies tells whether the action can act now; nil is always.
	Applies func() bool
	Do      func()
}

// Can tells whether the action has a Do and applies now.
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
