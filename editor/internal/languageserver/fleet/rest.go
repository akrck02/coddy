package fleet

import (
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// A server unasked for a while rests: it is stopped to give back its memory, and the next question
// starts it again from its index. Opening a file or pointing at a name does not wake it.

// DefaultRest is how long a server may go unasked before it rests, unless Fleet.Rest says another.
const DefaultRest = 15 * time.Minute

// shortestRestCheck is the least time between two checks for servers that may rest.
const shortestRestCheck = 10 * time.Millisecond

// watchRest checks, now and then while servers run, for those that may rest.
func (fleet *Fleet) watchRest() {
	if fleet.watchingRest || fleet.RunningCount() == 0 {
		return
	}
	fleet.watchingRest = true
	tick := make(chan struct{})
	time.AfterFunc(max(fleet.Rest/15, shortestRestCheck), func() { close(tick) })
	fleet.work.WhenDone(tick, func() {
		fleet.watchingRest = false
		fleet.restIdle(time.Now())
		fleet.watchRest()
	})
}

// restIdle stops the servers unasked for a while, once ready and idle: one stopped while it imports
// throws its import away, and kotlin-lsp its index too.
func (fleet *Fleet) restIdle(now time.Time) {
	for key, each := range fleet.places {
		if client := each.client; client != nil && client.Ready() && now.Sub(client.QuietSince()) >= fleet.Rest {
			fleet.Pause(key, client)
		}
	}
}

// Pause stops a server until it is asked something again.
func (fleet *Fleet) Pause(key string, client *languageserver.Client) {
	running := fleet.at(key)
	running.forget() // so its end is not taken for a crash
	running.resting = true
	fleet.touched()
	fleet.stop(key, client)
}

// Wake lets a resting server start again, as it is asked something.
func (fleet *Fleet) Wake(key string) {
	fleet.at(key).resting = false
	fleet.touched()
}
