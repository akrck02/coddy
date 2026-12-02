package shortcut

import (
	"slices"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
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

// newTable makes the table of commands in order, their keys changed by a profile's, when one is given
// (by action ID, as Profile keeps them). Of two that share an ID the first keeps it, and
// the other is told with action.TakenID.
func newTable(commands []Command, profile map[string][]string) (Table, error) {
	for each := range commands {
		if texts, given := profile[commands[each].ID]; given {
			keys := appliedKeys(commands[each].Keys, texts)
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
func (table *Table) Pressed(keys frame.Keys, typing bool, acts func(Command) bool) (Command, bool) {
	for _, each := range table.commands {
		if each.pressedBy(keys, typing) && acts(each) {
			return each, true
		}
	}
	return Command{}, false
}

// appliedKeys are an action's keys as a profile changes them, one chord per Coddy key in order; "" or
// an unreadable chord takes the key away. A changed key keeps whether Coddy's repeats.
func appliedKeys(builtIn []Press, texts []string) []Press {
	presses := make([]Press, 0, len(builtIn))
	for index, original := range builtIn {
		if index >= len(texts) {
			presses = append(presses, original)
			continue
		}
		press, err := Parse(texts[index])
		if err != nil {
			continue // taken away, or mistyped by hand: the key runs nothing
		}
		press.Repeats = original.Repeats
		// Esc and Tab answer whatever is held; a chord with modifiers asks for those
		press.AnyModifiers = original.AnyModifiers && !press.Command && !press.Alt && !press.Shift
		presses = append(presses, press)
	}
	return presses
}

// Conflict is what a key runs already, in a place the command of an id works in too: its
// description, "" when it runs nothing there.
func (table *Table) Conflict(id string, press Press) string {
	changed, found := table.Command(id)
	if !found {
		return ""
	}
	for _, each := range table.commands {
		if each.ID == id || !shareKeyboard(changed, each) {
			continue
		}
		for _, other := range each.Keys {
			if Text(other) == Text(press) {
				return each.Description
			}
		}
	}
	return ""
}

// shareKeyboard tells whether two commands can answer the same keys at once: one works anywhere,
// or both in the same place, and neither is kept to a mode the other is not.
func shareKeyboard(first, second Command) bool {
	samePlace := first.Place == second.Place || first.Place == Anywhere || second.Place == Anywhere
	return samePlace && (first.Owner == "" || second.Owner == "" || first.Owner == second.Owner)
}

// SetKey writes, in a profile's keys, a chord as a command's key at slot; another command loses
// the chord where both work. A chord that could be typed by mistake is refused.
func (table *Table) SetKey(keys map[string][]string, id string, slot int, press Press) error {
	if !Safe(press) {
		return NotAChord
	}
	changed, found := table.Command(id)
	if !found || slot < 0 || slot >= len(changed.Keys) {
		return NotAChord
	}
	for _, each := range table.commands {
		if each.ID == id || !shareKeyboard(changed, each) {
			continue
		}
		for other, chord := range each.Keys {
			if Text(chord) == Text(press) {
				keys[each.ID] = writtenKeys(keys[each.ID], each.Keys)
				keys[each.ID][other] = ""
			}
		}
	}
	keys[id] = writtenKeys(keys[id], changed.Keys)
	keys[id][slot] = Text(press)
	return nil
}

// writtenKeys are a command's keys as a profile writes them: the profile's own, else the current.
func writtenKeys(written []string, keys []Press) []string {
	if len(written) > 0 {
		return written
	}
	texts := make([]string, len(keys))
	for index, press := range keys {
		texts[index] = Text(press)
	}
	return texts
}
