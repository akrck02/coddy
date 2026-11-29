package lsp

import "time"

// A server that imports Gradle builds gets a Gradle home of its own, so the reader can stop its
// daemons without touching those of the person's builds or IDE.

// Gradle helps a server that imports Gradle builds. This package knows when a server needs it
// (Import); language/jvm knows how.
type Gradle interface {
	// PrepareHome makes a server's Gradle home and gives the environment pointing at it; nil on failure.
	PrepareHome(dataFolder string) []string
	// StopDaemons stops the daemons of a server's Gradle home and tells how many it stopped.
	StopDaemons(dataFolder string) int
	Daemons(dataFolder string) int
	// CannotImport says why a project's build cannot be imported; "" when it can.
	CannotImport(project string) string
	// Fingerprint names a project's build files as they are now; "" when it has none.
	Fingerprint(project string) string
	// HasModel tells whether a project has a model kept for its fingerprint.
	HasModel(dataFolder, project, fingerprint string) bool
	ModelFolder(dataFolder, project string) string
	// ExportFolder is where a server is asked to export the model it imported.
	ExportFolder(dataFolder string) string
	// ModelOf is a project's part of an exported model, and how many modules it holds.
	ModelOf(whole map[string]any, project string) (map[string]any, int)
	Modules(whole map[string]any) int
	// KeepModel keeps a project's model with the fingerprint of the build files it is of.
	KeepModel(dataFolder, project, fingerprint string, model map[string]any) error
}

// Kotlin-lsp's words for the model of a workspace it imported.
const (
	// ModelFile is the model's file name in a stand-in folder.
	ModelFile = "workspace.json"
	// ModelTool is its importer of a workspace.json, named in its buildTools option.
	ModelTool = "json"
	// ExportCommand is its command that writes the model it imported into a folder.
	ExportCommand = "exportWorkspace"
)

// Once a server has imported, its Gradle daemons (half a gigabyte or more each) only wait, so the
// reader stops them; a later import starts them again.
const (
	gradleCheck = 5 * time.Second
	// gradleSettle is how long a server must be idle before its daemons stop: an import may pause
	// between steps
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

// settled tells whether a server has been ready and idle for gradleSettle, with no import begun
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
	return now.Sub(quiet) >= gradleSettle
}

// Released are how many Gradle daemons the reader stopped after the last import, and when.
func (client *Client) Released() (int, time.Time) {
	client.lock.Lock()
	defer client.lock.Unlock()
	return client.released, client.releasedAt
}
