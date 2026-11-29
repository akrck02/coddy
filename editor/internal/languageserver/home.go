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

const (
	// importCheck is how often a server is looked at to tell whether it has settled
	importCheck = 5 * time.Second
	// importSettle is how long a server must be idle to be settled: an import may pause between steps
	importSettle = 20 * time.Second
)

// Daemons is how many daemons of the server's own build tool home run now; 0 when it has no home.
func (client *Client) Daemons() int {
	if !client.Server.ownsHome(client.data) {
		return 0
	}
	return client.Server.Import.Help.Home.Daemons(client.data)
}

// StopDaemons stops the daemons of the server's own build tool home, and tells how many it
// stopped; 0 when it has no home.
func (client *Client) StopDaemons() int {
	if !client.Server.ownsHome(client.data) {
		return 0
	}
	return client.Server.Import.Help.Home.StopDaemons(client.data)
}
