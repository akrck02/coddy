package pluginmode

import "github.com/akrck02/go-ui/remote"

// inputs are the pointer's inputs still to send to the plugin, in order, and the last one given.
// Moves and wheel turns merge into the input waiting last; presses and releases are kept apart, so
// no click is lost however slowly the plugin draws.
type inputs struct {
	waiting []remote.Input
	last    remote.Input
}

// add queues an input, merged with the last one waiting unless apart.
func (queued *inputs) add(given remote.Input, apart bool) {
	queued.last = given
	if count := len(queued.waiting); count > 0 && !apart {
		given.Wheel += queued.waiting[count-1].Wheel
		queued.waiting[count-1] = given
		return
	}
	queued.waiting = append(queued.waiting, given)
}

// next takes the first input waiting; found is false when none waits.
func (queued *inputs) next() (input remote.Input, found bool) {
	if len(queued.waiting) == 0 {
		return remote.Input{}, false
	}
	input, queued.waiting = queued.waiting[0], queued.waiting[1:]
	return input, true
}
