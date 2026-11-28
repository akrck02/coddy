package shortcut

import (
	"sync"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
)

// Binding is an action with the keys that ask for it: Coddy's own, or a profile's in their
// place. Every key of Coddy is a binding's, so the help lists them all and a profile can change
// any of them by the action's ID; a button that does what a key does draws the same binding, so
// its tip names the key.
type Binding struct {
	action.Action
	Keys []Press
}

// Hint is the label of the binding's first key, as a menu shows it beside the item ("⌘O"), or ""
// for an action no key asks for.
func (binding Binding) Hint() string {
	if len(binding.Keys) == 0 {
		return ""
	}
	return remembered(tip{press: binding.Keys[0]}, func() string { return Label(binding.Keys[0]) })
}

// Tip is what a button of the binding says when the pointer rests on it: the action's
// description and its key, "Settings (⌘,)".
func (binding Binding) Tip() string {
	if len(binding.Keys) == 0 {
		return binding.Description
	}
	hint := binding.Hint() // before the tip's, which holds the guard while it makes the text
	return remembered(tip{description: binding.Description, press: binding.Keys[0], full: true}, func() string {
		return binding.Description + " (" + hint + ")"
	})
}

// tip is what a tip or a hint is made of: buttons ask for theirs every frame, and a frame that
// changes nothing makes no new text (see TestAnIdleFrameMakesNothingThatOnlyChangesWithData).
type tip struct {
	description string
	press       Press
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

// Pressed is the first of the bindings, in their order, whose key the frame pressed and whose
// action applies now. While a text has the keyboard (typing), a press that types a character is
// left to the text, so a key bound to Space does not eat the spaces typed.
func Pressed(keys pane.Keys, bindings []Binding, typing bool) (Binding, bool) {
	for _, binding := range bindings {
		if binding.Applies != nil && !binding.Applies() {
			continue
		}
		for _, press := range binding.Keys {
			if typing && press.Types() {
				continue
			}
			if press.Matches(keys) {
				return binding, true
			}
		}
	}
	return Binding{}, false
}
