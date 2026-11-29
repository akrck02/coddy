package action

import "github.com/akrck02/go-renderer/failure"

// Catalog is every action of a program, by ID: what keys, buttons and menus run actions through.
type Catalog struct {
	actions []Action
	byID    map[string]int
}

// Add puts actions in the catalog; one whose ID is taken is left out, with TakenID.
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

// Run does the action of an ID: Unknown when none has it, CannotActNow when it does not apply.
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
