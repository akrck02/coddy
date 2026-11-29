package action

import (
	"errors"
	"testing"
)

func TestEachErrorHasItsCode(test *testing.T) {
	var catalog Catalog
	if err := catalog.Run("nothing"); !errors.Is(err, Unknown) {
		test.Errorf("an unknown action gave %v", err)
	}
	_ = catalog.Add(Action{ID: "never", Applies: func() bool { return false }}) // a new name: no error
	if err := catalog.Run("never"); !errors.Is(err, CannotActNow) {
		test.Errorf("an action that cannot act gave %v", err)
	}
	if err := catalog.Add(Action{ID: "never"}); !errors.Is(err, TakenID) {
		test.Errorf("a taken name gave %v", err)
	}
}
