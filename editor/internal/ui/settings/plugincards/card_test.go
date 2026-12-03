package plugincards

import (
	"strings"
	"testing"
)

func TestTheGridTakesAsManyColumnsAsCardsFit(test *testing.T) {
	cases := []struct {
		width   float32
		columns int
	}{
		{width: 200, columns: 1}, // too narrow even for one: one all the same
		{width: cardNarrowest, columns: 1},
		{width: 2*cardNarrowest + pluginsGap - 1, columns: 1},
		{width: 2*cardNarrowest + pluginsGap, columns: 2},
		{width: 1100, columns: 3},
	}
	for _, each := range cases {
		columns := pluginColumns(each.width)
		if columns != each.columns {
			test.Errorf("%v pixels take %d columns, want %d", each.width, columns, each.columns)
		}
		if columns > 1 && cardWidthOf(each.width, columns) < cardNarrowest {
			test.Errorf("%v pixels make cards %v wide, narrower than %d", each.width, cardWidthOf(each.width, columns), cardNarrowest)
		}
	}
}

// A command Coddy does not run says why: the password it asks for, or the installer missing.
func TestACommandToRunByHandSaysWhyCoddyDoesNotRunIt(test *testing.T) {
	if advice := handInstallAdvice("wick", "sudo dnf install wick"); !strings.Contains(advice, "password") {
		test.Errorf("a command run as the administrator says %q", advice)
	}
	if advice := handInstallAdvice("wick", "no-such-installer install wick"); !strings.Contains(advice, "uses no-such-installer") {
		test.Errorf("a command whose installer is missing says %q", advice)
	}
}
