package finder

import (
	"github.com/akrck02/coddy/editor/internal/ui/action"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	ui "github.com/akrck02/go-ui"
)

// Actions are the finder's keys while it is open: the arrows and the page keys move through what
// it found, and Tab switches between the names of the files and the text in them.
func (finder *Finder) Actions() []action.Action {
	open := func() bool { return finder.Open }
	move := func(rows int) func(*ui.Context) {
		return func(*ui.Context) { finder.selected += rows }
	}
	return []action.Action{
		{ID: "next", Icon: "arrow-down", Description: "The next one found", Applies: open,
			Keys: []shortcut.Press{shortcut.Chord("Down").Repeating()}, Do: move(1)},
		{ID: "previous", Icon: "arrow-up", Description: "The one found before", Applies: open,
			Keys: []shortcut.Press{shortcut.Chord("Up").Repeating()}, Do: move(-1)},
		{ID: "page-down", Icon: "chevrons-down", Description: "A page of what was found down", Applies: open,
			Keys: []shortcut.Press{shortcut.Chord("PageDown").Repeating()}, Do: move(finderRows)},
		{ID: "page-up", Icon: "chevrons-up", Description: "A page of what was found up", Applies: open,
			Keys: []shortcut.Press{shortcut.Chord("PageUp").Repeating()}, Do: move(-finderRows)},
		{ID: "switch-scope", Icon: "arrow-left-right", Description: "Find by the files' names, or by the text in them", Applies: open,
			Keys: []shortcut.Press{shortcut.Chord("Tab")}, Do: func(*ui.Context) { finder.setScope(finder.from.tabbed()) }},
	}
}
