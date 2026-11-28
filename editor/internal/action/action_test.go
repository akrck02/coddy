package action

import "testing"

// An action runs only when it can: a button or a key asking for it at the wrong time does nothing.
func TestAnActionRunsOnlyWhenItCan(test *testing.T) {
	ran := false
	save := Action{ID: "save", Do: func() { ran = true }, Applies: func() bool { return false }}
	if save.Run() || ran {
		test.Error("an action that does not apply ran")
	}
	if (Action{ID: "nothing"}).Run() {
		test.Error("an action that does nothing ran")
	}
	save.Applies = nil
	if !save.Run() || !ran {
		test.Error("an action that applies did not run")
	}
}
