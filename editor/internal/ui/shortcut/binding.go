package shortcut

import (
	"sync"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
)

// Binding is an action with the keys that ask for it: Coddy's own, or a profile's in their place.
type Binding struct {
	action.Action
	Keys []Press
}

// Hint is the label of the binding's first key ("⌘O"), or "" when no key asks for the action.
func (binding Binding) Hint() string {
	if len(binding.Keys) == 0 {
		return ""
	}
	return remembered(tip{press: binding.Keys[0]}, func() string { return Label(binding.Keys[0]) })
}

// Tip is what a button of the binding says when the pointer rests on it: "Settings (⌘,)".
func (binding Binding) Tip() string {
	if len(binding.Keys) == 0 {
		return binding.Description
	}
	hint := binding.Hint() // before the tip's, which holds the guard while it makes the text
	return remembered(tip{description: binding.Description, press: binding.Keys[0], full: true}, func() string {
		return binding.Description + " (" + hint + ")"
	})
}

// tip keys the remembered texts, so a frame that changes nothing makes no new text.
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

// Pressed is the first binding whose key the frame pressed and whose action applies now. While
// typing, a press that types a character is left to the text.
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
