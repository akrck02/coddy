// Package action is what a person can do in Coddy: one thing, with a name, a description, the
// keys that do it, when it can and what it does. A key, a button and a menu item that do the same
// thing are one action, so they say the same and do the same, and the help lists them all.
package action

import (
	"sync"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	ui "github.com/akrck02/go-ui"
)

// Action is one thing a person does: what the help says of it, the keys that do it, when it can,
// and what it does. Every key of Coddy is an action's, and so is every button or menu item that
// has a key, so its tip names the key a profile gave it.
type Action struct {
	// ID names the action in a profile of keys, and where a button asks for it: it stays when the
	// description changes
	ID          string
	Description string
	Icon        string
	// Keys are the keys that do it: Coddy's own, or a profile's in their place
	Keys []shortcut.Press
	// Applies tells whether the action can act now: its pane has the keyboard, its mode is on.
	// Nil is always.
	Applies func() bool
	Do      func(context *ui.Context)
}

// Can tells whether the action can act now: it does something, and it applies.
func (action Action) Can() bool {
	return action.Do != nil && (action.Applies == nil || action.Applies())
}

// Run does the action when it can, and tells whether it did.
func (action Action) Run(context *ui.Context) bool {
	if !action.Can() {
		return false
	}
	action.Do(context)
	return true
}

// Hint is the label of the action's first key, as a menu shows it beside the item ("⌘O"), or ""
// for an action no key does.
func (action Action) Hint() string {
	if len(action.Keys) == 0 {
		return ""
	}
	return remembered(tip{press: action.Keys[0]}, func() string { return shortcut.Label(action.Keys[0]) })
}

// Tip is what a button of the action says when the pointer rests on it: its description and its
// key, "Settings (⌘,)".
func (action Action) Tip() string {
	if len(action.Keys) == 0 {
		return action.Description
	}
	hint := action.Hint() // before the tip's, which holds the guard while it makes the text
	return remembered(tip{description: action.Description, press: action.Keys[0], full: true}, func() string {
		return action.Description + " (" + hint + ")"
	})
}

// tip is what a tip or a hint is made of: buttons ask for theirs every frame, and a frame that
// changes nothing makes no new text (see TestAnIdleFrameMakesNothingThatOnlyChangesWithData).
type tip struct {
	description string
	press       shortcut.Press
	// full is a tip with its description, not a hint alone
	full bool
}

// tips are the tips and hints made so far: few, since the actions and their keys are.
var (
	tips      = map[tip]string{}
	tipsGuard sync.Mutex
)

// remembered is the text made for a tip, made the first time it is asked for.
func remembered(key tip, make func() string) string {
	tipsGuard.Lock()
	defer tipsGuard.Unlock()
	if text, found := tips[key]; found {
		return text
	}
	text := make()
	tips[key] = text
	return text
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
