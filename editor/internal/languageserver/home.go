package languageserver

import "time"

// A server that imports builds may get a home of its own for their build tool, so the reader can
// stop the tool's daemons without touching those of the person's builds or IDE.

// Home is a home of its own for the build tool a server imports with (Gradle's, from language/jvm).
type Home interface {
	// Prepare makes the home in a server's data folder and gives the environment pointing at it;
	// nil on failure.
	Prepare(dataFolder string) []string
	// StopDaemons stops the home's daemons and tells how many it stopped.
	StopDaemons(dataFolder string) int
	Daemons(dataFolder string) int
}

// Builds is what a build tool tells of a project.
type Builds interface {
	// Fingerprint names the project's build files as they are now; "" when it has none.
	Fingerprint(project string) string
	// CannotImport says why the project cannot be imported; "" when it can.
	CannotImport(project string) string
}

// ModelParts reads the model a server exported of every project it imported.
type ModelParts interface {
	// Part is a project's part of the whole model, and how many modules it holds.
	Part(whole map[string]any, project string) (map[string]any, int)
	Modules(whole map[string]any) int
}

// Once a server has imported, its build tool's daemons (half a gigabyte or more each for Gradle)
// only wait, so the reader stops them; a later import starts them again.
const (
	importCheck = 5 * time.Second
	// importSettle is how long a server must be idle before its daemons stop: an import may pause
	// between steps
	importSettle = 20 * time.Second
)

// releaseDaemons stops the daemons of a server's home each time it is done importing, until it ends.
func (client *Client) releaseDaemons() {
	ticker := time.NewTicker(importCheck)
	defer ticker.Stop()
	importing := true // a server imports as it starts
	for {
		select {
		case <-client.exited:
			return
		case <-ticker.C:
		}
		if client.Busy() {
			importing = true
			continue
		}
		if importing && client.settled(time.Now()) {
			importing = false
			stopped := client.Server.Import.Help.Home.StopDaemons(client.data)
			client.lock.Lock()
			client.released, client.releasedAt = stopped, time.Now()
			client.lock.Unlock()
			client.changed()
		}
	}
}

// settled tells whether a server has been ready and idle for importSettle, with no import begun
// meanwhile: kotlin-lsp is ready as it starts and imports before it reports any work.
func (client *Client) settled(now time.Time) bool {
	client.lock.Lock()
	defer client.lock.Unlock()
	if !client.isReady() || len(client.working) > 0 {
		return false
	}
	quiet := later(client.readyAt, client.idleAt)
	for _, began := range client.imported {
		quiet = later(quiet, began)
	}
	return now.Sub(quiet) >= importSettle
}

// Released are how many daemons the reader stopped after the last import, and when.
func (client *Client) Released() (int, time.Time) {
	client.lock.Lock()
	defer client.lock.Unlock()
	return client.released, client.releasedAt
}
