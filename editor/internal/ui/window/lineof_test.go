package window

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/navigation"
)

func TestALineOfTheFileOpenHoldsItsUnsavedEdits(test *testing.T) {
	application, window, path := editingKeeper(test)
	typeText(window, "// ")
	if line := navigation.LineOf(&application.viewer, path, 0); line != "// package lamp" {
		test.Errorf("the first line of keeper.go, edited, is %q, want // package lamp", line)
	}
}
