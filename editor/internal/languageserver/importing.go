package languageserver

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

// keepsModels tells whether the server's imported models are kept.
func (server Server) keepsModels(dataFolder string) bool {
	help := server.Import.Help
	return server.Import.Models != nil && help.Builds != nil && help.Parts != nil && dataFolder != ""
}
