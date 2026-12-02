package uses

import (
	"fmt"
	"path"
	"sort"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// opened is a file of the name graph opened a level further: the declaration a use of it is in, a
// method or a class, and who uses that declaration.
type opened struct {
	declaration string
	users       []mode.Use
	asking      bool
}

const callerGap = 120 // between a file and the files that use its declaration

// open opens a file of the name graph a level further, asking its server who uses the declaration
// a use of it is in; or closes it again.
func (uses *Mode) open(file workspace.FileReference) {
	graph := &uses.nameGraph
	graph.forget()
	if graph.opened[file] != nil {
		delete(graph.opened, file)
		graph.canvas.fitted = false
		return
	}
	if uses.search == nil || len(uses.found.byFile[file]) == 0 {
		return
	}
	if graph.opened == nil {
		graph.opened = map[workspace.FileReference]*opened{}
	}
	book := graph.opened // a new search starts another
	book[file] = &opened{asking: true}
	asked := uses.search.UsersOf(uses.askedUse(file), func(declaration string, users []mode.Use) {
		uses.nameGraph.forget()
		if declaration == "" {
			delete(book, file)
			return
		}
		book[file] = &opened{declaration: declaration, users: users}
		uses.nameGraph.canvas.fitted = false
		if len(users) == 0 {
			uses.models.Toast.Say("No one else uses " + declaration)
		}
	})
	if !asked {
		delete(book, file)
	}
}

// askedUse is the use of a file to ask about: the one n went to, if it is there, or else its last,
// as the first is most often an import, in no declaration.
func (uses *Mode) askedUse(file workspace.FileReference) mode.Use {
	if uses.current >= 0 && uses.current < len(uses.found.uses) && uses.found.uses[uses.current].File == file {
		return uses.found.uses[uses.current]
	}
	indexes := uses.found.byFile[file]
	return uses.found.uses[indexes[len(indexes)-1]]
}

// fileLabel is a file box's label: its name, and the declaration it was opened on.
func (graph *nameGraph) fileLabel(file workspace.FileReference) string {
	label := path.Base(file.Path)
	switch further := graph.opened[file]; {
	case further == nil:
	case further.asking:
		label += " › …"
	default:
		label += " › " + further.declaration
	}
	return label
}

// placeCallers lays out, beside a file's box, the files that use the declaration it was opened on;
// below is how far down the outer column is filled, and is moved on.
func (graph *nameGraph) placeCallers(laid *scene, file workspace.FileReference, projects []*project.Project, fileBox int, side int, below *float32) {
	further := graph.opened[file]
	if further == nil || further.asking {
		return
	}
	files, byFile := callerFiles(further.users)
	beside := laid.boxes[fileBox]
	y := max(*below, beside.y)
	for _, caller := range files {
		label := path.Base(caller.Path)
		if caller.Project != file.Project {
			label = projects[caller.Project].Name + " · " + label
		}
		width := max(180, textWidth(label)+70)
		x := beside.x + beside.width + callerGap
		if side == 0 {
			x = beside.x - callerGap - width
		}
		laid.boxes = append(laid.boxes, box{x: x, y: y, width: width, height: fileHeight, label: label,
			detail: fmt.Sprint(len(byFile[caller])), kind: plainBox, target: -1, reveals: true, use: byFile[caller][0]})
		laid.arrows = append(laid.arrows, arrow{from: len(laid.boxes) - 1, to: fileBox})
		y += fileHeight + 6
	}
	*below = y + 6
}

// callerFiles are the files of some uses, by project and path, and the uses of each.
func callerFiles(users []mode.Use) ([]workspace.FileReference, map[workspace.FileReference][]mode.Use) {
	byFile := map[workspace.FileReference][]mode.Use{}
	var files []workspace.FileReference
	for _, user := range users {
		if byFile[user.File] == nil {
			files = append(files, user.File)
		}
		byFile[user.File] = append(byFile[user.File], user)
	}
	sort.Slice(files, func(first, second int) bool {
		one, other := files[first], files[second]
		return one.Project < other.Project || one.Project == other.Project && one.Path < other.Path
	})
	return files, byFile
}
