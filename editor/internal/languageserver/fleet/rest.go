package fleet

import (
	"context"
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

// Once a server has imported, its build tool's daemons (half a gigabyte or more each for Gradle)
// only wait, so the reader stops them; a later import starts them again.

// releaseCheck is how often a server with a home of its own is looked at, to release its daemons.
const releaseCheck = 5 * time.Second

// releaseDaemons stops the daemons of a server's own build tool home each time it is done
// importing, until it ends. importing is whether it may still be importing: so it is as it starts.
func (fleet *Fleet) releaseDaemons(key string, client *languageserver.Client, importing bool) {
	if !client.Server.Import.OwnHome || fleet.work.Synchronous() {
		return // a test's queue would wait here for ever
	}
	fleet.work.Run("release "+key, func(stop context.Context) func() {
		ticker := time.NewTicker(releaseCheck)
		defer ticker.Stop()
		for {
			select {
			case <-client.Exited():
				return nil
			case <-stop.Done():
				return nil
			case <-ticker.C:
			}
			if client.Busy() {
				importing = true
				continue
			}
			if importing && client.Settled(time.Now()) {
				stopped, at := client.StopDaemons(), time.Now()
				return func() {
					running := fleet.at(key)
					running.released, running.releasedAt = stopped, at
					fleet.touched()
					fleet.releaseDaemons(key, client, false)
				}
			}
		}
	})
}

// Released are how many daemons the reader stopped after a server's last import, by key, and when.
func (fleet *Fleet) Released(key string) (int, time.Time) {
	running := fleet.at(key)
	return running.released, running.releasedAt
}
