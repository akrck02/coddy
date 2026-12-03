// Package uses is the uses mode: every use of a name across the projects, listed file by file and
// marked in each file, with graphs of the uses and of what the projects depend on.
package uses

import (
	"fmt"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"sort"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/project/builds"
	"github.com/akrck02/coddy/editor/internal/workspace"

	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Mode is the uses mode.
type Mode struct {
	window mode.Window
	models pane.Models
	// search searches the uses again and finds who uses a declaration; nil does neither
	search mode.UsesSearch
	found  found
	note   string
	stale  bool // files changed on disk since the search
	// notePainter paints the note, made once: a closure made each frame would cost an allocation.
	// noteContext and noteStyle are what the frame painting it gave
	notePainter func(area draw2d.Rectangle, drawing *draw2d.List)
	noteContext *ui.Context
	noteStyle   ui.TextStyle
	// tabWords and pageWords are the titles' counts, written when what they count changes
	tabWords, pageWords kept.Value[usesTally, string]
	// current is the use n went to last, as an index in found.uses; -1 before the first
	current       int
	view          view
	nameGraph     nameGraph
	projectsGraph projectsGraph
}

// New makes the uses mode, reading projects' builds with the readers given.
func New(readers []builds.Reader) *Mode {
	return &Mode{found: newFound(), projectsGraph: projectsGraph{readers: readers}, current: -1}
}

// Name is the sidebar's title in this mode.
func (uses *Mode) Name() string { return "Uses" }

// Icon is the mode's icon on the rail.
func (uses *Mode) Icon() string { return "scan-search" }

// Description is the rail's tooltip.
func (uses *Mode) Description() string {
	return "Uses (3): every use of a name across the projects, file by file, and their graphs (⌥F7 on a name)"
}

// Start gives the mode its window.
func (uses *Mode) Start(window mode.Window, models pane.Models) {
	uses.window, uses.models = window, models
}

// ChangesOnly is false: the files listed are those with uses, changed or not.
func (uses *Mode) ChangesOnly() bool { return false }

// ShowsChanges is false: a file opens on its uses.
func (uses *Mode) ShowsChanges() bool { return false }

// Header says how many uses were ticked as seen.
func (uses *Mode) Header() string {
	if len(uses.found.uses) == 0 {
		return ""
	}
	return headerOf(uses.found.tally())
}

// FileButton ticks every use of the file as seen.
func (uses *Mode) FileButton(file workspace.FileReference) (viewer.Button, bool) {
	indexes := uses.found.byFile[file]
	if len(indexes) == 0 {
		return viewer.Button{}, false
	}
	return viewer.Button{Icon: "check-check", Tip: "Every use of the file seen", On: uses.found.ofFile(file).allSeen()}, true
}

// SetUses keeps the uses of a name found so far; a new name starts afresh, the same name keeps the
// uses ticked.
func (uses *Mode) SetUses(name string, home int, found []mode.Use, note string) {
	if uses.found.set(name, home, found, uses.models.Workspace.Projects) {
		uses.current = -1
		uses.nameGraph, uses.projectsGraph = nameGraph{}, projectsGraph{readers: uses.projectsGraph.readers}
	}
	uses.note, uses.stale = note, false
	uses.nameGraph.forget()
	uses.projectsGraph.forget() // it lights the projects with uses
	uses.models.Projects.Relist()
}

// SearchWith gives the mode what searches the uses again and finds who uses a declaration.
func (uses *Mode) SearchWith(search mode.UsesSearch) { uses.search = search }

// FilesChanged marks the uses found as stale, until they are searched again.
func (uses *Mode) FilesChanged() { uses.stale = uses.found.name != "" }

// SetUsesNote changes only the note, which changes many times a second, so the uses are not
// laid out again.
func (uses *Mode) SetUsesNote(note string) { uses.note = note }

// UsesIn are the uses of a file, by line, as spans of characters.
func (uses *Mode) UsesIn(file workspace.FileReference) map[int][]diff.Span {
	return uses.found.spansIn(file)
}

// ListedFiles are the files of a project with uses, once a search was made.
func (uses *Mode) ListedFiles(project int) ([]string, bool) {
	var paths []string
	for _, file := range uses.found.filesOf(project) {
		paths = append(paths, file.Path)
	}
	return paths, true
}

// ProjectOrder lists the projects as the uses go: the name's own, those with changes, the others.
func (uses *Mode) ProjectOrder() []int {
	rank := usesearch.Nearness(uses.models.Workspace.Projects, uses.found.home)
	order := make([]int, len(uses.models.Workspace.Projects))
	for index := range order {
		order[index] = index
	}
	sort.SliceStable(order, func(first, second int) bool { return rank[order[first]] < rank[order[second]] })
	return order
}

// Decorate counts the uses of each file, folder and project, those not confirmed yet apart ("2+1?"),
// and marks a file whose uses were all seen.
func (uses *Mode) Decorate(row sidebar.Row) sidebar.Decoration {
	counted := uses.found.counted[placeOf(row)]
	if counted.uses == 0 {
		return sidebar.Decoration{}
	}
	ink := sidebar.WarningInk
	if counted.allSeen() {
		ink = sidebar.PositiveInk
	}
	decoration := sidebar.Decoration{Words: []sidebar.Word{{Text: counted.text(), Ink: ink}}}
	if row.Kind == sidebar.FileRow {
		decoration.Mark = sidebar.OpenMark
		if counted.allSeen() {
			decoration.Mark = sidebar.DoneMark
		}
	}
	return decoration
}

// Press ticks every use of a file as seen, or none again; moveOn goes on to the next use not seen.
func (uses *Mode) Press(file workspace.FileReference, moveOn bool) {
	seen := !uses.found.ofFile(file).allSeen()
	for _, index := range uses.found.byFile[file] {
		uses.found.markSeen(uses.found.uses[index], seen)
	}
	uses.models.Projects.Relist() // the rows' ticks and the counts are made with the rows
	if seen && moveOn {
		uses.goToUnseen()
	}
}

// Bindings are the uses mode's keys; each has Alt or is a function key, so that none is a letter
// typed by mistake.
func (uses *Mode) Bindings() []shortcut.Binding {
	actions := []shortcut.Binding{
		{Action: action.Action{ID: "next-use", Icon: "arrow-down", Description: "Next use, across files",
			Do: func() { uses.step(1) }}, Keys: []shortcut.Press{shortcut.Chord("F3")}},
		{Action: action.Action{ID: "previous-use", Icon: "arrow-up", Description: "Previous use, across files",
			Do: func() { uses.step(-1) }}, Keys: []shortcut.Press{shortcut.Chord("Shift+F3")}},
		{Action: action.Action{ID: "tick-use", Icon: "check", Description: "Tick the use as seen and go to the next not seen",
			Do: func() { uses.tick() }}, Keys: []shortcut.Press{shortcut.Chord("Alt+V")}},
		{Action: action.Action{ID: "search-again", Icon: "refresh-cw", Description: "Search the uses again",
			Do: func() { uses.searchAgain() }}, Keys: []shortcut.Press{shortcut.Chord("Alt+R")}},
		{Action: action.Action{ID: "fit-graph", Icon: "scan", Description: "Fit the graph in the window",
			Do: func() {
				uses.nameGraph.canvas.fitted, uses.projectsGraph.canvas.fitted = false, false
			}}, Keys: []shortcut.Press{shortcut.Chord("Alt+0")}},
	}
	for index, name := range viewNames {
		chosen := view(index)
		actions = append(actions, shortcut.Binding{Action: action.Action{ID: viewIDs[index], Icon: "eye", Description: "Show the uses as " + name,
			Do: func() { uses.view = chosen }}, Keys: []shortcut.Press{shortcut.Chord(fmt.Sprint("Alt+", index+1))}})
	}
	return actions
}

// step goes to the next use (step 1) or the previous one (-1), going round, opening its file.
func (uses *Mode) step(step int) {
	if len(uses.found.uses) == 0 {
		uses.models.Toast.Say("No uses: press ⌥F7 on a name")
		return
	}
	next := uses.current + step
	if uses.current < 0 && step < 0 {
		next = len(uses.found.uses) - 1
	}
	uses.goTo((next + len(uses.found.uses)) % len(uses.found.uses))
}

// goTo opens a use, in the list view.
func (uses *Mode) goTo(index int) {
	uses.current, uses.view = index, listView
	use := uses.found.uses[index]
	uses.window.RevealLine(use.File, use.Line)
}

// tick ticks the use n went to last as seen, and goes to the next not seen.
func (uses *Mode) tick() {
	if uses.current < 0 || uses.current >= len(uses.found.uses) {
		uses.step(1)
		return
	}
	uses.found.markSeen(uses.found.uses[uses.current], true)
	uses.goToUnseen()
}

// goToUnseen goes to the first use after the current one not seen yet, going round.
func (uses *Mode) goToUnseen() {
	for offset := 1; offset <= len(uses.found.uses); offset++ {
		index := (max(uses.current, 0) + offset) % len(uses.found.uses)
		if !uses.found.seen[uses.found.uses[index]] {
			uses.goTo(index)
			return
		}
	}
	uses.models.Toast.Say("Every use has been seen")
}

// searchAgain makes the search again, when the window can.
func (uses *Mode) searchAgain() {
	if uses.search != nil && uses.found.name != "" {
		uses.search.SearchUsesAgain()
		return
	}
	uses.models.Toast.Say("No search to make again: press ⌥F7 on a name")
}

// headerOf says how many uses were seen, and how many are only probable: "1 of 4 seen · 1 probable".
func headerOf(tally usesTally) string {
	header := fmt.Sprintf("%d of %d seen", tally.seen, tally.uses)
	if tally.probables > 0 {
		header += fmt.Sprintf(" · %d probable", tally.probables)
	}
	return header
}
