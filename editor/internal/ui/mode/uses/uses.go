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
)

// Host is what the uses mode needs from its window beyond any mode's: searching again.
type Host interface {
	mode.Window
	// SearchUsesAgain makes the last search of uses again, from the start.
	SearchUsesAgain()
	// UsersOf asks the server of a use's file for the declaration the use is in and who uses it;
	// done gets them once known. It tells whether it asked.
	UsersOf(use mode.Use, done func(declaration string, users []mode.Use)) bool
}

// Mode is the uses mode.
type Mode struct {
	// readers read the projects' builds, for the graph of what depends on what
	readers []builds.Reader
	window  mode.Window
	models  pane.Models
	name    string
	home    int
	uses    []mode.Use // in the order n goes through them
	note    string
	// tabWords and pageWords are the titles' counts, written when what they count changes
	tabWords, pageWords kept.Value[usesTally, string]
	seen                map[mode.Use]bool
	// seenUses and probables count the uses seen and the probable ones, kept as they change, so the
	// titles need not walk the uses each frame
	seenUses, probables int
	// byFile are the uses of each file, as indexes in uses
	byFile map[workspace.FileReference][]int
	// current is the use n went to last, as an index in uses; -1 before the first
	current int
	view    view
	graphs  graphs
}

// New makes the uses mode, reading projects' builds with the readers given.
func New(readers []builds.Reader) *Mode {
	return &Mode{readers: readers, seen: map[mode.Use]bool{}, byFile: map[workspace.FileReference][]int{}, current: -1}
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
	if len(uses.uses) == 0 {
		return ""
	}
	return headerOf(uses.tally())
}

// FileButton ticks every use of the file as seen.
func (uses *Mode) FileButton(file workspace.FileReference) (viewer.Button, bool) {
	indexes := uses.byFile[file]
	if len(indexes) == 0 {
		return viewer.Button{}, false
	}
	return viewer.Button{Icon: "check-check", Tip: "Every use of the file seen", On: uses.fileSeen(file)}, true
}

// SetUses keeps the uses of a name found so far; a new name starts afresh, the same name keeps the
// uses ticked.
func (uses *Mode) SetUses(name string, home int, found []mode.Use, note string) {
	if name != uses.name || home != uses.home {
		uses.seen, uses.current = map[mode.Use]bool{}, -1
		uses.graphs = graphs{}
	}
	uses.name, uses.home, uses.note = name, home, note
	uses.forgetNameScene()
	uses.uses = append(uses.uses[:0], found...)
	uses.sortUses()
	uses.byFile = map[workspace.FileReference][]int{}
	for index, use := range uses.uses {
		uses.byFile[use.File] = append(uses.byFile[use.File], index)
	}
	uses.count()
	uses.window.Relist()
}

// SetUsesNote changes only the note, which changes many times a second, so the uses are not
// laid out again.
func (uses *Mode) SetUsesNote(note string) { uses.note = note }

// sortUses orders the uses: the name's own project first, then the projects with changes, then
// the others; in each, by file and line.
func (uses *Mode) sortUses() {
	rank := usesearch.Nearness(uses.models.Workspace.Projects, uses.home)
	sort.SliceStable(uses.uses, func(first, second int) bool {
		one, other := uses.uses[first], uses.uses[second]
		if rank[one.File.Project] != rank[other.File.Project] {
			return rank[one.File.Project] < rank[other.File.Project]
		}
		if one.File != other.File {
			return one.File.Project < other.File.Project || one.File.Project == other.File.Project && one.File.Path < other.File.Path
		}
		return one.Line < other.Line || one.Line == other.Line && one.Start < other.Start
	})
}

// UsesIn are the uses of a file, by line, as spans of characters.
func (uses *Mode) UsesIn(file workspace.FileReference) map[int][]diff.Span {
	indexes := uses.byFile[file]
	if len(indexes) == 0 {
		return nil
	}
	marked := map[int][]diff.Span{}
	for _, index := range indexes {
		use := uses.uses[index]
		marked[use.Line] = append(marked[use.Line], diff.Span{Start: use.Start, End: use.End})
	}
	return marked
}

// ListedFiles are the files of a project with uses, once a search was made.
func (uses *Mode) ListedFiles(project int) ([]string, bool) {
	var paths []string
	for file := range uses.byFile {
		if file.Project == project {
			paths = append(paths, file.Path)
		}
	}
	sort.Strings(paths)
	return paths, true
}

// ProjectOrder lists the projects as the uses go: the name's own, those with changes, the others.
func (uses *Mode) ProjectOrder() []int {
	rank := usesearch.Nearness(uses.models.Workspace.Projects, uses.home)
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
	count, seen, probable := uses.countUnder(row)
	if count == 0 {
		return sidebar.Decoration{}
	}
	ink := sidebar.WarningInk
	if seen == count {
		ink = sidebar.PositiveInk
	}
	decoration := sidebar.Decoration{Words: []sidebar.Word{{Text: countText(count-probable, probable), Ink: ink}}}
	if row.Kind == sidebar.FileRow {
		decoration.Mark = sidebar.OpenMark
		if seen == count {
			decoration.Mark = sidebar.DoneMark
		}
	}
	return decoration
}

// countUnder counts the uses under a row, those seen, and those not confirmed yet.
func (uses *Mode) countUnder(row sidebar.Row) (count, seen, probable int) {
	for file, indexes := range uses.byFile {
		if file.Project != row.Project || !under(row, file.Path) {
			continue
		}
		for _, index := range indexes {
			count++
			if uses.seen[uses.uses[index]] {
				seen++
			}
			if uses.uses[index].Probable {
				probable++
			}
		}
	}
	return count, seen, probable
}

// countText writes a count of uses, those not confirmed yet apart: "3", "2+1?", "1?".
func countText(sure, probable int) string {
	switch {
	case probable == 0:
		return fmt.Sprint(sure)
	case sure == 0:
		return fmt.Sprint(probable, "?")
	}
	return fmt.Sprint(sure, "+", probable, "?")
}

// under tells whether a file's path is the row's file, or inside its folder or project.
func under(row sidebar.Row, path string) bool {
	switch row.Kind {
	case sidebar.FileRow:
		return path == row.Path
	case sidebar.FolderRow:
		return len(path) > len(row.Path) && path[:len(row.Path)] == row.Path && path[len(row.Path)] == '/'
	case sidebar.ProjectRow:
		return true
	}
	return false
}

// Press ticks every use of a file as seen, or none again; moveOn goes on to the next use not seen.
func (uses *Mode) Press(file workspace.FileReference, moveOn bool) {
	seen := !uses.fileSeen(file)
	for _, index := range uses.byFile[file] {
		uses.markSeen(uses.uses[index], seen)
	}
	uses.window.Relist() // the rows' ticks and the counts are made with the rows
	if seen && moveOn {
		uses.goToUnseen()
	}
}

// fileSeen tells whether every use of a file was seen.
func (uses *Mode) fileSeen(file workspace.FileReference) bool {
	for _, index := range uses.byFile[file] {
		if !uses.seen[uses.uses[index]] {
			return false
		}
	}
	return len(uses.byFile[file]) > 0
}

// count counts the uses seen and the probable ones again, as the uses change.
func (uses *Mode) count() {
	uses.seenUses, uses.probables = 0, 0
	for _, use := range uses.uses {
		if uses.seen[use] {
			uses.seenUses++
		}
		if use.Probable {
			uses.probables++
		}
	}
}

// markSeen ticks a use as seen, or not seen again, keeping the count of those seen.
func (uses *Mode) markSeen(use mode.Use, seen bool) {
	if uses.seen[use] == seen {
		return
	}
	uses.seen[use] = seen
	if seen {
		uses.seenUses++
		return
	}
	uses.seenUses--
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
				uses.graphs.name.fitted, uses.graphs.projects.fitted = false, false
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
	if len(uses.uses) == 0 {
		uses.models.Toast.Say("No uses: press ⌥F7 on a name")
		return
	}
	next := uses.current + step
	if uses.current < 0 && step < 0 {
		next = len(uses.uses) - 1
	}
	uses.goTo((next + len(uses.uses)) % len(uses.uses))
}

// goTo opens a use, in the list view.
func (uses *Mode) goTo(index int) {
	uses.current, uses.view = index, listView
	use := uses.uses[index]
	uses.window.RevealLine(use.File, use.Line)
}

// tick ticks the use n went to last as seen, and goes to the next not seen.
func (uses *Mode) tick() {
	if uses.current < 0 || uses.current >= len(uses.uses) {
		uses.step(1)
		return
	}
	uses.markSeen(uses.uses[uses.current], true)
	uses.goToUnseen()
}

// goToUnseen goes to the first use after the current one not seen yet, going round.
func (uses *Mode) goToUnseen() {
	for offset := 1; offset <= len(uses.uses); offset++ {
		index := (max(uses.current, 0) + offset) % len(uses.uses)
		if !uses.seen[uses.uses[index]] {
			uses.goTo(index)
			return
		}
	}
	uses.models.Toast.Say("Every use has been seen")
}

// searchAgain makes the search again, when the window can.
func (uses *Mode) searchAgain() {
	if host, can := uses.window.(Host); can && uses.name != "" {
		host.SearchUsesAgain()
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
