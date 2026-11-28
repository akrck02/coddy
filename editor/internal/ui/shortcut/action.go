package shortcut

import (
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	ui "github.com/akrck02/go-ui"
)

// Action is one thing a person does with the keyboard: what the help says of it, the keys that
// do it, when it can, and what it does. Every key of Coddy is an action's, so the help lists
// them all and a profile can change any of them by its ID.
type Action struct {
	// ID names the action in a profile of keys: it stays when the description changes
	ID          string
	Description string
	Icon        string
	// Keys are Coddy's own keys for it; a profile changes them
	Keys []Press
	// Applies tells whether the action can act now: its pane has the keyboard, its mode is on.
	// Nil is always.
	Applies func() bool
	Do      func(context *ui.Context)
}

// Pressed is the first of the actions, in their order, whose key the frame pressed and that
// applies now. While a text has the keyboard (typing), a press that types a character is left to
// the text, so a key bound to Space does not eat the spaces typed.
func Pressed(keys pane.Keys, actions []Action, typing bool) (Action, bool) {
	for _, action := range actions {
		if action.Applies != nil && !action.Applies() {
			continue
		}
		for _, press := range action.Keys {
			if typing && press.Types() {
				continue
			}
			if press.Matches(keys) {
				return action, true
			}
		}
	}
	return Action{}, false
}
