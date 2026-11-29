package fleet

import (
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// importingBefore is a server this one waits for that is still starting or importing; "" for none.
func (fleet *Fleet) importingBefore(server languageserver.Server) string {
	for key := range fleet.starting {
		if slices.Contains(server.Import.After, strings.Fields(key)[0]) {
			return strings.Fields(key)[0]
		}
	}
	for key, client := range fleet.running {
		if slices.Contains(server.Import.After, client.Server.Name) && !client.Ready() {
			return strings.Fields(key)[0]
		}
	}
	return ""
}

// importable tells whether a server can read a project, leaving out builds it would fail to import.
func (fleet *Fleet) importable(server languageserver.Server, project string) bool {
	if !server.Import.OwnHome || server.Import.Help.Builds == nil {
		return true
	}
	why, known := fleet.cannotImport[project]
	if !known {
		why = server.Import.Help.Builds.CannotImport(project)
		fleet.cannotImport[project] = why
		fleet.touched()
	}
	return why == ""
}
