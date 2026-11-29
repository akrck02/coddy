package finder

import (
	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
)

// Bindings are the finder's keys while it is open: arrows and page keys move, Tab switches scope.
func (finder *Finder) Bindings() []shortcut.Binding {
	open := func() bool { return finder.Open }
	move := func(rows int) func() {
		return func() { finder.selected += rows }
	}
	return []shortcut.Binding{
		{Action: action.Action{ID: "next", Icon: "arrow-down", Description: "The next one found",
			Applies: open, Do: move(1)}, Keys: []shortcut.Press{shortcut.Chord("Down").Repeating()}},
		{Action: action.Action{ID: "previous", Icon: "arrow-up", Description: "The one found before",
			Applies: open, Do: move(-1)}, Keys: []shortcut.Press{shortcut.Chord("Up").Repeating()}},
		{Action: action.Action{ID: "page-down", Icon: "chevrons-down", Description: "A page of what was found down",
			Applies: open, Do: move(finderRows)}, Keys: []shortcut.Press{shortcut.Chord("PageDown").Repeating()}},
		{Action: action.Action{ID: "page-up", Icon: "chevrons-up", Description: "A page of what was found up",
			Applies: open, Do: move(-finderRows)}, Keys: []shortcut.Press{shortcut.Chord("PageUp").Repeating()}},
		{Action: action.Action{ID: "switch-scope", Icon: "arrow-left-right", Description: "Find by the files' names, or by the text in them",
			Applies: open, Do: func() { finder.setScope(finder.source().tabbed()) }}, Keys: []shortcut.Press{shortcut.Chord("Tab")}},
	}
}
