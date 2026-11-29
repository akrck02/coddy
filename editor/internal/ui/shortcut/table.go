package shortcut

import (
	"slices"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/go-renderer/failure"
)

// Place is where a command works, as its window names the places; Anywhere is everywhere.
type Place int

// Anywhere is the place of a command that works wherever the keyboard is.
const Anywhere Place = 0

// Command is an action and its keys, with where it works and what the keys screen says of it.
type Command struct {
	Binding
	// Topic is the section of the keys screen it is listed in, as its window numbers them
	Topic int
	Place Place
	// Owner is the name of the mode the command is kept to, "" for one that works in every mode
	Owner string
	// InDialogs runs the command even while a dialog is open (quitting, the finder's own keys)
	InDialogs bool
	// Changed tells whether the profile chosen gave it other keys than Coddy's own
	Changed bool
}

// Table is every command of a window, in the order keys are matched, with the keys of the profile
// chosen: Coddy's own, or a profile's in their place, as Zed's keymap keeps them with their contexts.
type Table struct {
	commands []Command
	byID     map[string]int
}

// NewTable makes the table of commands in order, their keys changed by a profile's, when one is given
// (by action ID, as Profile keeps them). Of two that share an ID the first keeps it, and
// the other is told with action.TakenID.
func NewTable(commands []Command, profile map[string][]string) (Table, error) {
	for each := range commands {
		if texts, given := profile[commands[each].ID]; given {
			keys := Applied(commands[each].Keys, texts)
			commands[each].Changed = !sameChords(keys, commands[each].Keys)
			commands[each].Keys = keys
		}
	}
	byID := make(map[string]int, len(commands))
	var taken error
	for index, each := range commands {
		if _, found := byID[each.ID]; found {
			taken = failure.Wrap(action.TakenID, each.ID, nil)
			continue
		}
		byID[each.ID] = index
	}
	return Table{commands: commands, byID: byID}, taken
}

// sameChords tells whether two lists of keys are the same keys, in the same order.
func sameChords(first, second []Press) bool {
	return slices.EqualFunc(first, second, func(one, other Press) bool { return Text(one) == Text(other) })
}

// Commands are every command, in the order keys are matched.
func (table *Table) Commands() []Command { return table.commands }

// Command is the command of an ID, with the keys it has now.
func (table *Table) Command(id string) (Command, bool) {
	index, found := table.byID[id]
	if !found {
		return Command{}, false
	}
	return table.commands[index], true
}

// Action is the action of an ID, making the table an action.Catalog.
func (table *Table) Action(id string) (action.Action, bool) {
	command, found := table.Command(id)
	return command.Action, found
}

// Pressed is the first command whose key the frame pressed and that acts now; acts is asked only of
// commands whose key was pressed. While typing, a key that types a character is left to the text.
func (table *Table) Pressed(keys pane.Keys, typing bool, acts func(Command) bool) (Command, bool) {
	for _, each := range table.commands {
		if each.PressedBy(keys, typing) && acts(each) {
			return each, true
		}
	}
	return Command{}, false
}
