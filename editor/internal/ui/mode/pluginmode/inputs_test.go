package pluginmode

import (
	"testing"

	"github.com/akrck02/go-ui/remote"
)

func TestMovesMergeWhileAPressAndItsReleaseStayApart(test *testing.T) {
	var queued inputs
	queued.add(remote.Input{PointerX: 1, Wheel: 1}, false)
	queued.add(remote.Input{PointerX: 2, Wheel: 1}, false)         // a move: merged, its wheel added
	queued.add(remote.Input{PointerX: 2, PointerDown: true}, true) // a press: apart
	queued.add(remote.Input{PointerX: 2}, true)                    // its release: apart
	var sent []remote.Input
	for input, found := queued.next(); found; input, found = queued.next() {
		sent = append(sent, input)
	}
	if len(sent) != 3 || sent[0].PointerX != 2 || sent[0].Wheel != 2 || !sent[1].PointerDown || sent[2].PointerDown {
		test.Errorf("the plugin is sent %+v, want the move merged with wheel 2, then the press, then the release", sent)
	}
	if queued.last.PointerX != 2 || queued.last.PointerDown {
		test.Errorf("the last input is %+v, want the release", queued.last)
	}
}
