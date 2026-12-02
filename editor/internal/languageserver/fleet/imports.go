package fleet

import (
	"path/filepath"
	"sort"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/datafolder"
	"github.com/akrck02/coddy/editor/internal/project"
)

// ImportHelp is the help the servers that import builds get from what knows their build tool and
// model; a part left nil gives none of its help.
type ImportHelp struct {
	// Tool is the build tool's name as people know it ("Gradle"), for the reader to say what it does.
	Tool string
	// Home is a home of its own for the build tool of a server with Import.OwnHome.
	Home   languageserver.Home
	Builds datafolder.Builds
	Parts  datafolder.ModelParts
}

// keepsModels tells whether a server's imported models are kept: it says how to export them, and
// its build tool and model are known.
func (help ImportHelp) keepsModels(server languageserver.Server) bool {
	return server.Import.Models != nil && help.Builds != nil && help.Parts != nil
}

// homeOf is the build tool home of its own a server was given, whose daemons the fleet counts and
// stops; nil when it uses the person's, whose daemons are left alone.
func (help ImportHelp) homeOf(server languageserver.Server, dataFolder string) languageserver.Home {
	if !server.Import.OwnHome || dataFolder == "" {
		return nil
	}
	return help.Home
}

// ImportChecks tell which projects the servers that import builds can import, asking the build
// tool once per project: a build it would fail to import is left out.
type ImportChecks struct {
	builds  datafolder.Builds // nil: every project is importable
	reasons map[string]string // why each project asked about cannot be imported, by folder; "" when it can
}

// CannotImport says why the servers that import builds leave a project out; "" when they do not.
func (checks *ImportChecks) CannotImport(project string) string { return checks.reasons[project] }

// importable tells whether a server can read a project, and whether the build tool was asked now,
// so what is shown of it changed.
func (checks *ImportChecks) importable(server languageserver.Server, project string) (importable, asked bool) {
	if !server.Import.OwnHome || checks.builds == nil {
		return true, false
	}
	why, known := checks.reasons[project]
	if !known {
		why = checks.builds.CannotImport(project)
		checks.reasons[project] = why
	}
	return why == "", !known
}

// leftOut are the projects of a server's languages whose build it cannot import.
func (checks *ImportChecks) leftOut(server languageserver.Server, projects []*project.Project) []LeftOutProject {
	if !server.Import.OwnHome {
		return nil
	}
	var left []LeftOutProject
	for _, project := range projects {
		if why := checks.reasons[project.Path]; why != "" && hasFileOf(project, server) {
			left = append(left, LeftOutProject{Name: filepath.Base(project.Path), Why: why})
		}
	}
	sort.Slice(left, func(first, second int) bool { return left[first].Name < left[second].Name })
	return left
}
