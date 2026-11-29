package servers

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
)

func TestTheServersButtonSaysTheReadersMode(test *testing.T) {
	ready := fleet.View{State: fleet.Ready, Fraction: 1}
	reading := fleet.View{State: fleet.Working, Fraction: 0.4}
	cases := []struct {
		views    []fleet.View
		mode     serversMode
		fraction float32
		broken   bool
	}{
		{nil, textOnly, -1, false},
		{[]fleet.View{{State: fleet.Resting, Fraction: -1}}, textOnly, -1, false},
		{[]fleet.View{ready, reading}, serversLoading, 0.4, false},
		{[]fleet.View{ready, {State: fleet.Broken, Fraction: -1}}, serversFull, 1, true},
	}
	for _, each := range cases {
		mode, fraction, broken := modeOf(each.views)
		if mode != each.mode || fraction != each.fraction || broken != each.broken {
			test.Errorf("%+v is mode %d at %v (broken %t), want %d at %v (%t)", each.views, mode, fraction, broken, each.mode, each.fraction, each.broken)
		}
	}
}
