package lsp

import (
	"os"
	"path/filepath"
	"strings"
)

// Server is a language server the reader knows how to run, as a plugin.json declares it.
type Server struct {
	Name    string // as the reader shows it: "gopls"
	Command string
	// DataFlag, when set, is followed by the folder where the server keeps its index (jdtls's -data).
	Arguments []string
	DataFlag  string
	Languages []string // the protocol's names of the languages it reads
	// OnePerWindow runs one server for the window's projects, as workspace folders; otherwise one
	// runs per root, the folder holding one of RootMarkers.
	OnePerWindow       bool
	RootMarkers        []string
	Install            string   // what to run to install it, said when it is missing
	Environment        []string // added to the reader's own, as "NAME=value"
	InstallEnvironment []string
	Options            map[string]any
	// Settings are the server's settings by section, answered to workspace/configuration.
	Settings map[string]any
	// FoldersInOptions gives the workspace folders in initializationOptions too: jdtls reads them
	// there, and from the parameters only the first.
	FoldersInOptions bool
	// ReadsAll reads every project with a file of its languages, not only those in sight: an index
	// per set of projects would otherwise be rebuilt cold each time the filter changed.
	ReadsAll bool
	Ready    Readiness
	Memory   Memory
	Index    Index
	Import   Import
}

// Readiness is when a server has read the projects. Without either field, it is ready once initialized.
type Readiness struct {
	// Status is the language/status type the server sends once ready (jdtls's ServiceReady).
	Status string
	// AfterWork makes a server ready once its first reported work ends, or after workGrace if it
	// reports none: kotlin-lsp answers nothing until its import is done.
	AfterWork bool
}

// Memory is what a server's JVM may take, and how it is told.
type Memory struct {
	// Most is the JVM's memory limit ("2g"), given with Flag or in Variable, a JVM options variable.
	Most     string
	Flag     string
	Variable string
	// JVMOptions go in Variable after the memory limit.
	JVMOptions []string
}

// Index is where a server keeps its index in its data folder, and how much of it the reader keeps.
type Index struct {
	// Folder is where the server builds one index per set of workspace folders; the reader keeps
	// the Keep used last and removes the others.
	Folder string
	Keep   int
	// Option is the initialization option naming the index folder; without it kotlin-lsp keeps its
	// indexes in the person's caches, out of the reader's reach.
	Option string
	// Retired are folders where an older reader kept indexes; they are removed as old ones.
	Retired []string
	// NeedsFree is how many bytes must be free on the data folder's disk to start: a full disk breaks it.
	NeedsFree uint64
}

// Import is how a server that imports Gradle builds is helped with them.
type Import struct {
	// Models keeps each imported project's model and reuses it while its build files stay the same.
	Models bool
	// OwnGradle gives the server a Gradle home of its own, whose daemons the reader stops.
	OwnGradle bool
	// After are the servers whose import it waits for: two imports at once take too much memory.
	After []string
	// Gradle gives the help Models and OwnGradle ask for; without it the server gets none.
	Gradle Gradle
}

// ownsGradle tells whether the server is given a Gradle home of its own.
func (server Server) ownsGradle(dataFolder string) bool {
	return server.Import.OwnGradle && server.Import.Gradle != nil && dataFolder != ""
}

// setting is the value of a section of settings, "java" or "java.import", if there is one.
func (server Server) setting(section string) any {
	var found any = server.Settings
	for _, name := range strings.Split(section, ".") {
		level, nested := found.(map[string]any)
		if !nested {
			return nil
		}
		found = level[name]
	}
	return found
}

// ServerFor is the server of a language among those given, if one reads it.
func ServerFor(servers []Server, language string) (Server, bool) {
	for _, server := range servers {
		for _, each := range server.Languages {
			if each == language {
				return server, true
			}
		}
	}
	return Server{}, false
}

// RootOf is the root a server runs in for a file: the nearest folder in the project holding a root
// marker, or the project itself.
func (server Server) RootOf(project, file string) string {
	if server.OnePerWindow {
		return ""
	}
	for folder := filepath.Dir(file); ; folder = filepath.Dir(folder) {
		for _, marker := range server.RootMarkers {
			if _, err := os.Stat(filepath.Join(folder, marker)); err == nil {
				return folder
			}
		}
		if rel, err := filepath.Rel(project, folder); err != nil || rel == "." || filepath.Dir(folder) == folder {
			return project
		}
	}
}
