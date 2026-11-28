package action

import "github.com/akrck02/go-renderer/failure"

// Catalog is every action of a program, by ID, in the order they were added. It is what any
// way of asking for an action runs it through: the keys, the buttons and the menu today, and a
// command line, a tool for a language model or a remote window tomorrow, each by the action's
// name, so they all do the same thing.
type Catalog struct {
	actions []Action
	byID    map[string]int
}

// Add puts actions in the catalog. One whose ID another already has is left out, and the error
// says which (TakenID): the first keeps the name.
func (catalog *Catalog) Add(actions ...Action) error {
	if catalog.byID == nil {
		catalog.byID = map[string]int{}
	}
	var taken error
	for _, each := range actions {
		if _, found := catalog.byID[each.ID]; found {
			taken = failure.Wrap(TakenID, each.ID, nil)
			continue
		}
		catalog.byID[each.ID] = len(catalog.actions)
		catalog.actions = append(catalog.actions, each)
	}
	return taken
}

// Find is the action of an ID.
func (catalog *Catalog) Find(id string) (Action, bool) {
	index, found := catalog.byID[id]
	if !found {
		return Action{}, false
	}
	return catalog.actions[index], true
}

// All are the catalog's actions, in the order they were added.
func (catalog *Catalog) All() []Action {
	return catalog.actions
}

// Run does the action of an ID: Unknown when no action has it, CannotActNow when it does not
// apply.
func (catalog *Catalog) Run(id string) error {
	found, known := catalog.Find(id)
	if !known {
		return failure.Wrap(Unknown, id, nil)
	}
	if !found.Run() {
		return failure.Wrap(CannotActNow, id, nil)
	}
	return nil
}
