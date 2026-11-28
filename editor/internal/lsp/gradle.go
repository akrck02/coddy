package lsp

import "time"

// A server that imports Gradle builds (jdtls, kotlin-lsp) is given a Gradle home of its own, in
// its data folder (Gradle.PrepareHome), whose daemons the reader stops once the server has
// imported and with the server, never touching those of the person's builds or IDE.

// Gradle is what helps a server that imports Gradle builds: language/jvm's. This package knows
// when a server needs the help (Import), not how it is given.
type Gradle interface {
	// PrepareHome makes a server's Gradle home in its data folder and gives the environment that
	// points the server at it; nil when it could not be made.
	PrepareHome(dataFolder string) []string
	// StopDaemons stops the daemons of a server's Gradle home and tells how many it stopped;
	// Daemons tells how many run now.
	StopDaemons(dataFolder string) int
	Daemons(dataFolder string) int
	// CannotImport says why a project's build cannot be imported; "" when it can.
	CannotImport(project string) string
	// Fingerprint names a project's build files as they are now; "" when it has none.
	Fingerprint(project string) string
	// HasModel tells whether a project has a model kept for its fingerprint, and ModelFolder is
	// the stand-in folder that holds it.
	HasModel(dataFolder, project, fingerprint string) bool
	ModelFolder(dataFolder, project string) string
	// ExportFolder is where a server is asked to export the model it imported.
	ExportFolder(dataFolder string) string
	// ModelOf is a project's part of a model exported, and how many of its modules it holds;
	// Modules is how many modules a model holds in all.
	ModelOf(whole map[string]any, project string) (map[string]any, int)
	Modules(whole map[string]any) int
	// KeepModel keeps a project's model with the fingerprint of the build files it is of.
	KeepModel(dataFolder, project, fingerprint string, model map[string]any) error
}

// Kotlin-lsp's words for the model of a workspace it imported.
const (
	// ModelFile is the model, where its json importer reads it in a stand-in folder.
	ModelFile = "workspace.json"
	// ModelTool is its importer of a workspace.json, named in its buildTools option.
	ModelTool = "json"
	// ExportCommand is its command that writes the model it imported into a folder.
	ExportCommand = "exportWorkspace"
)

// Once a server has imported the projects, its Gradle daemons only wait, half a gigabyte or more
// each, for an import that may never come: the reader stops them, and a later import starts them
// again.
const (
	// gradleCheck is how often a server is looked at for daemons to stop
	gradleCheck = 5 * time.Second
	// gradleSettle is how long a server must have been ready, with no work running, before its
	// daemons are stopped: between two steps of an import it may report none for a moment
	gradleSettle = 20 * time.Second
)

// releaseGradle stops the Gradle daemons of a server each time it is done importing, until it ends.
func (client *Client) releaseGradle() {
	ticker := time.NewTicker(gradleCheck)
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
			stopped := client.Server.Import.Gradle.StopDaemons(client.data)
			client.lock.Lock()
			client.released, client.releasedAt = stopped, time.Now()
			client.lock.Unlock()
			client.changed()
		}
	}
}

// settled tells whether a server is ready, with no work running, and has been for gradleSettle,
// nor begun importing a project meanwhile: kotlin-lsp is ready as it starts, and imports before
// it reports any work.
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
	return now.Sub(quiet) >= gradleSettle
}

// Released are the Gradle daemons the reader stopped once the server was done importing last, and
// when; none before.
func (client *Client) Released() (int, time.Time) {
	client.lock.Lock()
	defer client.lock.Unlock()
	return client.released, client.releasedAt
}
