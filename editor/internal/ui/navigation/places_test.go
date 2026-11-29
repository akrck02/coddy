package navigation

import "testing"

func TestANameIsFoundEachTimeItStandsAsAWordInALine(test *testing.T) {
	columns := wordColumns("    Lamp lamp = new Lamp(); // Lamps", "Lamp")
	if len(columns) != 2 || columns[0] != 4 || columns[1] != 20 {
		test.Errorf("Lamp stands at %v, want [4 20]", columns)
	}
}
