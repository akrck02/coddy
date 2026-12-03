package action

import (
	"errors"
	"testing"
)

// actions is a catalog of actions kept by ID.
type actions map[string]Action

func (catalog actions) Action(id string) (Action, bool) {
	found, known := catalog[id]
	return found, known
}

func TestACatalogRunsAnActionByItsName(test *testing.T) {
	saved := 0
	catalog := actions{
		"save": {ID: "save", Do: func() { saved++ }},
		"quit": {ID: "quit", Do: func() {}, Applies: func() bool { return false }},
	}
	if err := Run(catalog, "save"); err != nil || saved != 1 {
		test.Fatalf("running save gave %v, and saved %d times", err, saved)
	}
	if err := Run(catalog, "open"); !errors.Is(err, Unknown) {
		test.Errorf("running an action nobody added gave %v", err)
	}
	if err := Run(catalog, "quit"); !errors.Is(err, CannotActNow) {
		test.Errorf("running an action that does not apply gave %v", err)
	}
}
