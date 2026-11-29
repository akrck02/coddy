package languageserver

import "time"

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

// Import is how a server that imports its projects' builds is helped with them.
type Import struct {
	// Models keeps each imported project's model, read again while its build files stay the same;
	// nil keeps none.
	Models *ModelExport
	// OwnHome gives the server's build tool a home of its own, whose daemons the reader stops.
	OwnHome bool
	// After are the servers whose import it waits for: two imports at once take too much memory.
	After []string
	// Log is how the server names each project as it begins to import it; left empty, it names none.
	Log ImportLog
	// Help is what knows the build tool and the model; a part left nil gives none of its help.
	Help ImportHelp
}

// ModelExport is how a server exports the model it imported, and reads it back from a folder
// (kotlin-lsp's: exportWorkspace writes workspace.json, read by its json build tool). A
// plugin.json declares it as is.
type ModelExport struct {
	Command string `json:"command"` // the workspace/executeCommand that writes the model into a folder
	File    string `json:"file"`    // the model's file in that folder, and in the folder a project is read from
	Option  string `json:"option"`  // the initialization option that names each such folder's build tool
	Tool    string `json:"tool"`    // the build tool, named in Option, that reads File
}

// ImportLog is a notification whose message names a project a server begins to import, after
// Prefix (kotlin-lsp's intellij/importLog: "Importing with Gradle: <folder>"). A plugin.json
// declares it as is; an empty Prefix names no project.
type ImportLog struct {
	Method string `json:"method"`
	Prefix string `json:"prefix"`
}

// ImportHelp is the help a server's imports get from what knows their build tool and model.
type ImportHelp struct {
	// Tool is the build tool's name as people know it ("Gradle"), for the reader to say what it does.
	Tool   string
	Home   Home
	Builds Builds
	Parts  ModelParts
}

// ownsHome tells whether the server is given a home of its own for its build tool.
func (server Server) ownsHome(dataFolder string) bool {
	return server.Import.OwnHome && server.Import.Help.Home != nil && dataFolder != ""
}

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

// importSettle is how long a server must be idle to be settled: an import may pause between steps.
const importSettle = 20 * time.Second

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
