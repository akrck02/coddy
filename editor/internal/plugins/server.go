package plugins

import (
	"path/filepath"
	"slices"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// LanguageServer is how Coddy runs a plugin whose program is a language server. Only Languages
// is needed; the rest tune servers such as Java's and Kotlin's.
type LanguageServer struct {
	// Languages are the protocol's names of the languages it reads: ["python"].
	Languages []string `json:"languages"`
	// RootMarkers are files whose folder is a project's root for the server: ["pyproject.toml"].
	RootMarkers []string `json:"rootMarkers"`
	// DataFlag, when set, is followed on the command line by a folder for the server's data
	// (jdtls's "-data").
	DataFlag string `json:"dataFlag"`
	// OnePerWindow runs one server for the window, each project a workspace folder.
	OnePerWindow bool `json:"onePerWindow"`
	// ReadsAll reads every project with a file of its languages, not only those in sight.
	ReadsAll bool `json:"readsAll"`
	// FoldersInOptions also puts the workspace folders in InitializationOptions (jdtls reads only
	// the first otherwise).
	InitializationOptions map[string]any `json:"initializationOptions"`
	FoldersInOptions      bool           `json:"foldersInOptions"`
	// Settings are the server's settings by section, as workspace/configuration asks for them.
	Settings map[string]any `json:"settings"`
	Ready    ServerReady    `json:"ready"`
	Memory   ServerMemory   `json:"memory"`
	Index    ServerIndex    `json:"index"`
	Import   ServerImport   `json:"import"`
}

// ServerReady is when a server is ready; without either field, once it is initialized.
type ServerReady struct {
	// Status is the language/status type it sends once ready ("ServiceReady").
	Status string `json:"status"`
	// AfterWork makes it ready once the first work it reports ends.
	AfterWork bool `json:"afterWork"`
}

// ServerMemory is the most memory a server's JVM may take ("2g"), given after Flag on its command
// line ("--jvm-arg=-Xmx") or in Variable, an environment variable of JVM options.
type ServerMemory struct {
	Most     string `json:"most"`
	Flag     string `json:"flag"`
	Variable string `json:"variable"`
}

// ServerIndex is where, in its data folder, a server keeps its indexes (one per set of
// projects), and how many Coddy keeps.
type ServerIndex struct {
	Folder string `json:"folder"`
	Keep   int    `json:"keep"`
	// Option is the initialization option that tells the server where to keep its index.
	Option string `json:"option"`
	// Retired are folders where an older Coddy kept indexes, removed as old indexes are.
	Retired []string `json:"retired"`
	// NeedsFreeGigabytes must be free on the data folder's disk for the server to start.
	NeedsFreeGigabytes uint64 `json:"needsFreeGigabytes"`
}

// ServerImport is how Coddy helps a server that imports its projects' builds.
type ServerImport struct {
	// Models keeps each imported project's model, reused while its build files do not change.
	Models *ServerModels `json:"models"`
	// OwnHome gives the server's build tool a home of its own, whose daemons stop with it.
	OwnHome bool `json:"ownHome"`
	// After are the servers whose import this one waits for before it starts.
	After []string `json:"after"`
	// Log is the notification naming each project the server begins to import, after Prefix.
	Log languageserver.ImportLog `json:"log"`
}

// ServerModels are a server's words for the model it imported (languageserver.ModelExport).
type ServerModels struct {
	Command string `json:"command"`
	File    string `json:"file"`
	Option  string `json:"option"`
	Tool    string `json:"tool"`
}

const bytesPerGigabyte = 1 << 30

// Server is the plugin's program as a language server; found is false for a plugin that does not
// speak the Language Server Protocol.
func (manifest Manifest) Server() (server languageserver.Server, found bool) {
	declared := manifest.Contributes.LanguageServer
	if manifest.Speaks != SpeaksLanguageServer || declared == nil || len(manifest.Command) == 0 {
		return languageserver.Server{}, false
	}
	server = declared.server(manifest.Command)
	for _, requirement := range manifest.Requires {
		if requirement.Program == server.Name {
			server.Install, server.InstallEnvironment = requirement.InstallCommand(), requirement.Environment
		}
	}
	return server, true
}

func (declared LanguageServer) server(command []string) languageserver.Server {
	return languageserver.Server{
		Name: filepath.Base(command[0]), Command: command[0], Arguments: slices.Clone(command[1:]),
		Languages: declared.Languages, RootMarkers: declared.RootMarkers,
		DataFlag: declared.DataFlag, OnePerWindow: declared.OnePerWindow, ReadsAll: declared.ReadsAll,
		Options: declared.InitializationOptions, FoldersInOptions: declared.FoldersInOptions,
		Settings: declared.Settings,
		Ready:    languageserver.Readiness{Status: declared.Ready.Status, AfterWork: declared.Ready.AfterWork},
		Memory:   languageserver.Memory{Most: declared.Memory.Most, Flag: declared.Memory.Flag, Variable: declared.Memory.Variable},
		Index: languageserver.Index{Folder: declared.Index.Folder, Keep: declared.Index.Keep, Option: declared.Index.Option,
			Retired: declared.Index.Retired, NeedsFree: declared.Index.NeedsFreeGigabytes * bytesPerGigabyte},
		Import: languageserver.Import{Models: declared.Import.models(), OwnHome: declared.Import.OwnHome, After: declared.Import.After,
			Log: declared.Import.Log},
	}
}

// models are the words for a server's models, nil when it keeps none.
func (declared ServerImport) models() *languageserver.ModelExport {
	if declared.Models == nil {
		return nil
	}
	words := declared.Models
	return &languageserver.ModelExport{Command: words.Command, File: words.File, Option: words.Option, Tool: words.Tool}
}
