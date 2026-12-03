package action

import "github.com/akrck02/go-renderer/failure"

// Catalog is every action of a program, by ID: what keys, buttons, menus and any caller by name
// run actions through.
type Catalog interface {
	// Action is the action of an ID; found is false when no action has it.
	Action(id string) (action Action, found bool)
}

// Run does the action of an ID: Unknown when none has it, CannotActNow when it does not apply.
func Run(catalog Catalog, id string) error {
	found, known := catalog.Action(id)
	if !known {
		return failure.Wrap(Unknown, id, nil)
	}
	if !found.Run() {
		return failure.Wrap(CannotActNow, id, nil)
	}
	return nil
}
