package manifest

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
	// StatusMethod is the notification by which it says what it does ("language/status").
	StatusMethod string                   `json:"statusMethod"`
	Ready        languageserver.Readiness `json:"ready"`
	Memory       languageserver.Memory    `json:"memory"`
	Index        ServerIndex              `json:"index"`
	Import       ServerImport             `json:"import"`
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
	Models *languageserver.ModelExport `json:"models"`
	// OwnHome gives the server's build tool a home of its own, whose daemons stop with it.
	OwnHome bool `json:"ownHome"`
	// After are the servers whose import this one waits for before it starts.
	After []string `json:"after"`
	// Log is the notification naming each project the server begins to import, after Prefix.
	Log languageserver.ImportLog `json:"log"`
}

const bytesPerGigabyte = 1 << 30

// Server is the plugin's program as a language server; found is false for a plugin that does not
// speak the Language Server Protocol.
func (manifest Manifest) Server() (server languageserver.Server, found bool) {
	declared := manifest.Contributes.LanguageServer
	if manifest.Speaks != SpeaksLanguageServer || declared == nil || len(manifest.Command) == 0 {
		return languageserver.Server{}, false
	}
	server = manifest.asWritten(declared.server(manifest.Command))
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
		Settings: declared.Settings, StatusMethod: declared.StatusMethod,
		Ready: declared.Ready, Memory: declared.Memory,
		Index: languageserver.Index{Folder: declared.Index.Folder, Keep: declared.Index.Keep, Option: declared.Index.Option,
			Retired: declared.Index.Retired, NeedsFree: declared.Index.NeedsFreeGigabytes * bytesPerGigabyte},
		Import: languageserver.Import{Models: declared.Import.Models, OwnHome: declared.Import.OwnHome, After: declared.Import.After,
			Log: declared.Import.Log},
	}
}
