package fleet

import (
	"context"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/datafolder"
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
// only wait, so the reader stops them; a later import starts them again. The first import's
// models are kept then too, so the next start reads them instead of importing.

// settleCheck is how often a server that imports builds is looked at, to tell it has settled.
const settleCheck = 5 * time.Second

// afterImports keeps a server's models once its first import settles, and stops its build tool's
// daemons each time one does, until it ends. first is whether no import has settled yet.
func (fleet *Fleet) afterImports(key string, client *languageserver.Client, first bool) {
	imports := client.Server.Import.OwnHome || client.Server.Import.Models != nil
	if !imports || fleet.work.Synchronous() {
		return // a queue that runs each job at once would wait here for as long as the server runs
	}
	models := fleet.at(key).models
	keeps := first && len(models.ToImport) > 0
	fleet.work.Run("imports "+key, func(stop context.Context) func() {
		if !settled(stop, client, first, settleCheck) {
			return nil
		}
		why := ""
		if keeps {
			if err := datafolder.KeepModels(client, fleet.help.Parts, models); err != nil {
				why = err.Error()
			}
		}
		stopped, at := client.StopDaemons(), time.Now()
		return func() {
			running := fleet.at(key)
			running.released, running.releasedAt = stopped, at
			if keeps {
				running.modelsAt, running.modelsErr = at, why
			}
			fleet.touched()
			fleet.afterImports(key, client, false)
		}
	})
}

// readingCheck is how often a starting server is looked at; it must be ready twice in a row.
const readingCheck = 2 * time.Second

// rememberReading keeps in a server's data folder how long it takes to read the projects, once it
// has, so the next start can say how long is left.
func (fleet *Fleet) rememberReading(client *languageserver.Client) {
	if client.DataFolder() == "" || fleet.work.Synchronous() {
		return // a queue that runs each job at once would wait here until the server is ready
	}
	fleet.work.Run("", func(stop context.Context) func() {
		ticker := time.NewTicker(readingCheck)
		defer ticker.Stop()
		var readyAt time.Time
		for {
			select {
			case <-client.Exited():
				return nil
			case <-stop.Done():
				return nil
			case now := <-ticker.C:
				if !client.Ready() {
					readyAt = time.Time{}
					continue
				}
				if readyAt.IsZero() {
					readyAt = now
					continue
				}
				datafolder.RememberReading(client.DataFolder(), readyAt.Sub(client.Started()))
				return nil
			}
		}
	})
}

// settling is what tells that a server's import has settled.
type settling interface {
	Exited() <-chan struct{}
	Busy() bool
	Settled(now time.Time) bool
}

// settled waits for a server's import to settle, looking every so often: once it works again,
// unless importing says it may still be importing, as it is when it starts. False when it ended
// or the wait was stopped, so the wait never outlives the server.
func settled(stop context.Context, server settling, importing bool, every time.Duration) bool {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-server.Exited():
			return false
		case <-stop.Done():
			return false
		case <-ticker.C:
		}
		if server.Busy() {
			importing = true
			continue
		}
		if importing && server.Settled(time.Now()) {
			return true
		}
	}
}

// Released are how many daemons the reader stopped after a server's last import, by key, and when.
func (fleet *Fleet) Released(key string) (int, time.Time) {
	running := fleet.at(key)
	return running.released, running.releasedAt
}
