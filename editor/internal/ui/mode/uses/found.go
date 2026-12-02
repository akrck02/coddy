package uses

import (
	"fmt"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"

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

// text writes the count, those not confirmed yet apart: "3", "2+1?", "1?".
func (counted counts) text() string {
	sure := counted.uses - counted.probable
	switch {
	case counted.probable == 0:
		return fmt.Sprint(sure)
	case sure == 0:
		return fmt.Sprint(counted.probable, "?")
	}
	return fmt.Sprint(sure, "+", counted.probable, "?")
}

// allSeen tells whether there are uses and each was seen.
func (counted counts) allSeen() bool { return counted.uses > 0 && counted.seen == counted.uses }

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

// found are the uses of a name found so far, in the order to go through them, with those ticked
// as seen and the counts under each place kept as they change, so that a relist or a frame reads
// them without walking the uses.
type found struct {
	name string
	// home is the project the name was asked in
	home int
	uses []mode.Use
	seen map[mode.Use]bool
	// counted are the uses under each place
	counted map[place]counts
	// byFile are the uses of each file, as indexes in uses
	byFile map[workspace.FileReference][]int
}

// newFound holds no uses yet.
func newFound() found {
	return found{seen: map[mode.Use]bool{}, counted: map[place]counts{}, byFile: map[workspace.FileReference][]int{}}
}

// set keeps the uses of a name, ordered from the projects open; a new name starts afresh, the
// same name keeps the uses ticked. It tells whether the name is new.
func (found *found) set(name string, home int, uses []mode.Use, projects []*project.Project) (fresh bool) {
	fresh = name != found.name || home != found.home
	if fresh {
		found.seen = map[mode.Use]bool{}
	}
	found.name, found.home = name, home
	found.uses = append(found.uses[:0], uses...)
	found.sort(projects)
	found.byFile = map[workspace.FileReference][]int{}
	for index, use := range found.uses {
		found.byFile[use.File] = append(found.byFile[use.File], index)
	}
	found.count()
	return fresh
}

// sort orders the uses: the name's own project first, then the projects with changes, then the
// others; in each, by file and line.
func (found *found) sort(projects []*project.Project) {
	rank := usesearch.Nearness(projects, found.home)
	sort.SliceStable(found.uses, func(first, second int) bool {
		one, other := found.uses[first], found.uses[second]
		if rank[one.File.Project] != rank[other.File.Project] {
			return rank[one.File.Project] < rank[other.File.Project]
		}
		if one.File != other.File {
			return one.File.Project < other.File.Project || one.File.Project == other.File.Project && one.File.Path < other.File.Path
		}
		return one.Line < other.Line || one.Line == other.Line && one.Start < other.Start
	})
}

// count counts the uses under every place again, as the uses change.
func (found *found) count() {
	found.counted = map[place]counts{}
	for _, use := range found.uses {
		for _, each := range placesOf(use.File) {
			counted := found.counted[each]
			counted.uses++
			if found.seen[use] {
				counted.seen++
			}
			if use.Probable {
				counted.probable++
			}
			found.counted[each] = counted
		}
	}
}

// markSeen ticks a use as seen, or not seen again, keeping the counts of the places it is in.
func (found *found) markSeen(use mode.Use, seen bool) {
	if found.seen[use] == seen {
		return
	}
	found.seen[use] = seen
	change := -1
	if seen {
		change = 1
	}
	for _, each := range placesOf(use.File) {
		counted := found.counted[each]
		counted.seen += change
		found.counted[each] = counted
	}
}

// ofFile are the counts of a file's uses.
func (found *found) ofFile(file workspace.FileReference) counts {
	return found.counted[place{file.Project, file.Path}]
}

// spansIn are the uses of a file, by line, as spans of characters; nil for a file with none.
func (found *found) spansIn(file workspace.FileReference) map[int][]diff.Span {
	indexes := found.byFile[file]
	if len(indexes) == 0 {
		return nil
	}
	marked := map[int][]diff.Span{}
	for _, index := range indexes {
		use := found.uses[index]
		marked[use.Line] = append(marked[use.Line], diff.Span{Start: use.Start, End: use.End})
	}
	return marked
}

// filesOf are the files of a project with uses, by path.
func (found *found) filesOf(project int) []workspace.FileReference {
	var files []workspace.FileReference
	for file := range found.byFile {
		if file.Project == project {
			files = append(files, file)
		}
	}
	sort.Slice(files, func(first, second int) bool { return files[first].Path < files[second].Path })
	return files
}

// projects are the projects with uses, in the order the uses go.
func (found *found) projects() []int {
	var projects []int
	seen := map[int]bool{}
	for _, use := range found.uses {
		if !seen[use.File.Project] {
			seen[use.File.Project] = true
			projects = append(projects, use.File.Project)
		}
	}
	return projects
}

// tally counts the uses as the titles say them.
func (found *found) tally() usesTally {
	return usesTally{name: found.name, uses: len(found.uses), files: len(found.byFile),
		seen: found.counted[everywhere].seen, probables: found.counted[everywhere].probable}
}
