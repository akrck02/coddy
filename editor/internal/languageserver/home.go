package languageserver

import "time"

// A server that imports builds may get a home of its own for their build tool, so the reader can
// stop the tool's daemons without touching those of the person's builds or IDE.

// Home is a home of its own for the build tool a server imports with (Gradle's, from language/jvm/gradle).
type Home interface {
	// Prepare makes the home in a server's data folder and gives the environment pointing at it;
	// nil on failure.
	Prepare(dataFolder string) []string
	// StopDaemons stops the home's daemons and tells how many it stopped.
	StopDaemons(dataFolder string) int
	Daemons(dataFolder string) int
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
		if importing && client.report.settled(time.Now()) {
			importing = false
			client.report.noteReleased(client.Server.Import.Help.Home.StopDaemons(client.data))
		}
	}
}

// Daemons is how many daemons of the server's own build tool home run now; 0 when it has no home.
func (client *Client) Daemons() int {
	if !client.Server.ownsHome(client.data) {
		return 0
	}
	return client.Server.Import.Help.Home.Daemons(client.data)
}
