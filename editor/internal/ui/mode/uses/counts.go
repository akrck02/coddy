package uses

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// place is a file, a folder or a project of the sidebar: its project and its path, "" for the
// project itself.
type place struct {
	project int
	path    string
}

// counts are the uses under a place: all of them, those seen and those only probable.
type counts struct {
	uses, seen, probable int
}

// everywhere is the place every project is in, which the titles count.
var everywhere = place{project: -1}

// placesOf are the places a file is in: the file, each folder holding it, its project and everywhere.
func placesOf(file workspace.FileReference) []place {
	places := []place{{file.Project, file.Path}, {file.Project, ""}, everywhere}
	for end := strings.LastIndexByte(file.Path, '/'); end > 0; end = strings.LastIndexByte(file.Path[:end], '/') {
		places = append(places, place{file.Project, file.Path[:end]})
	}
	return places
}

// placeOf is the place a row of the sidebar shows.
func placeOf(row sidebar.Row) place {
	if row.Kind == sidebar.ProjectRow {
		return place{project: row.Project}
	}
	return place{row.Project, row.Path}
}

// count counts the uses under every place again, as the uses change, so that a relist or a frame
// reads each row's counts without walking the uses.
func (uses *Mode) count() {
	uses.counted = map[place]counts{}
	for _, use := range uses.uses {
		for _, each := range placesOf(use.File) {
			counted := uses.counted[each]
			counted.uses++
			if uses.seen[use] {
				counted.seen++
			}
			if use.Probable {
				counted.probable++
			}
			uses.counted[each] = counted
		}
	}
}

// markSeen ticks a use as seen, or not seen again, keeping the counts of the places it is in.
func (uses *Mode) markSeen(use mode.Use, seen bool) {
	if uses.seen[use] == seen {
		return
	}
	uses.seen[use] = seen
	change := -1
	if seen {
		change = 1
	}
	for _, each := range placesOf(use.File) {
		counted := uses.counted[each]
		counted.seen += change
		uses.counted[each] = counted
	}
}

// fileSeen tells whether every use of a file was seen.
func (uses *Mode) fileSeen(file workspace.FileReference) bool {
	counted := uses.counted[place{file.Project, file.Path}]
	return counted.uses > 0 && counted.seen == counted.uses
}
