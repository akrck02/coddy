package action

import (
	"errors"
	"testing"
)

// Any way of asking for an action by its name runs the same one, and is told why when it cannot.
func TestACatalogRunsAnActionByItsName(test *testing.T) {
	saved := 0
	var catalog Catalog
	if err := catalog.Add(Action{ID: "save", Do: func() { saved++ }}); err != nil {
		test.Fatal(err)
	}
	if err := catalog.Run("save"); err != nil || saved != 1 {
		test.Fatalf("running save gave %v, and saved %d times", err, saved)
	}
	if err := catalog.Run("open"); !errors.Is(err, Unknown) {
		test.Errorf("running an action nobody added gave %v", err)
	}
	if err := catalog.Add(Action{ID: "quit", Do: func() {}, Applies: func() bool { return false }}); err != nil {
		test.Fatal(err)
	}
	if err := catalog.Run("quit"); !errors.Is(err, CannotActNow) {
		test.Errorf("running an action that does not apply gave %v", err)
	}
}

// Two actions cannot share a name: the first keeps it, so a name always means one thing.
func TestTheFirstActionKeepsItsName(test *testing.T) {
	var catalog Catalog
	err := catalog.Add(Action{ID: "save", Description: "first"}, Action{ID: "save", Description: "second"})
	if !errors.Is(err, TakenID) {
		test.Errorf("adding a name twice gave %v", err)
	}
	if found, _ := catalog.Find("save"); found.Description != "first" || len(catalog.All()) != 1 {
		test.Errorf("save is %q among %d actions", found.Description, len(catalog.All()))
	}
}
