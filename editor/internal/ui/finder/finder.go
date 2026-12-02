// Package finder finds a file by its name or by a text it holds, in any project, or lists the uses
// of a name a language server found, and opens what is chosen at its line. Each of these is a
// source behind one panel: what a source finds changes, the field, the list and the keys do not.
package finder

import (
	"fmt"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Scope is what the finder searches: the names of the files, what they hold, or the uses of a name.
type Scope int

const (
	NamesScope      Scope = iota // fuzzy, over every file's project and path
	ContentScope                 // the lines that hold the text typed, in every file
	ReferencesScope              // the places a name is used, from a language server; typing narrows them
)

// Window is what the finder needs from the window it opens over.
type Window interface {
	// OpenAt opens a file at a line, shows it in the sidebar and gives it the keyboard.
	OpenAt(file workspace.FileReference, line int)
}

// Finder finds a file by part of its name, a text it holds or a use of a name, and opens it at the line.
type Finder struct {
	models pane.Models
	// candidates are every file the names search can find
	candidates *[]Candidate

	Open      bool
	focusNext bool
	Scope     Scope
	Query     string
	asked     string // the query the matches are for
	Stale     bool   // the projects changed since the matches were found
	matches   []Match
	selected  int
	list      pane.Scroller

	// a newer content search, typed while one runs, replaces it
	Hits      []ContentHit
	searching bool
	truncated bool

	// Name says what references are, the places a server gave ("uses of Keeper"); Hits are those kept
	Name       string
	references []ContentHit
	// Home is the project listed first among uses; Note says how the list is still being made
	Home int
	Note string
	// Project is the only project the content search reads, -1 for every one
	Project     int
	projectName string
}

// ContentHit is a line found by the content search.
type ContentHit struct {
	project int
	changed bool
	status  versioncontrol.Status
	versioncontrol.Hit
	length int // how many characters were found, for a use of a name; 0 is the query's length
	// where and text are made with the hit, as its row is painted every frame
	where, text string
}

// newContentHit is a hit of a project of the window, with the words its row shows.
func newContentHit(projects []*project.Project, project int, change versioncontrol.Change, changed bool, hit versioncontrol.Hit, length int) ContentHit {
	return ContentHit{project: project, changed: changed, status: change.Status, Hit: hit, length: length,
		where: fmt.Sprintf("%s/%s:%d", projects[project].Name, hit.Path, hit.Line),
		text:  strings.ReplaceAll(hit.Text, "\t", "    ")}
}

// Project is the place of the hit's project in the window.
func (hit ContentHit) Project() int { return hit.project }

const (
	finderLimit       = 200
	finderRowHeight   = 36
	contentRowHeight  = 50
	finderRows        = 12
	contentRows       = 9
	contentMinLength  = 2   // shorter texts match nearly every line
	contentHitLimit   = 400 // lines kept from a search across every project
	contentPerFile    = 6   // lines kept from each file
	contentPause      = 180 * time.Millisecond
	contentSearch     = "content search" // the key of the search running, which a newer one replaces
	finderPanelRadius = 14
)

// New is a finder that reads and acts on the models, and finds files by name among candidates,
// kept by the window as the projects change.
func New(models pane.Models, candidates *[]Candidate) Finder {
	return Finder{models: models, candidates: candidates}
}

// Show opens the finder on a scope, with nothing typed, searching every project.
func (finder *Finder) Show(scope Scope) {
	finder.ShowIn(scope, -1, "")
}

// ShowIn opens the finder on a scope, with nothing typed, searching only the project at a place
// (named name), or every project for -1.
func (finder *Finder) ShowIn(scope Scope, project int, name string) {
	finder.Project, finder.projectName = project, name
	finder.Open = true
	finder.focusNext = true
	finder.Scope = scope
	finder.Query = ""
	finder.Stale = true
	finder.selected = 0
	finder.list.Offset = 0
	finder.Hits, finder.searching = nil, false
}

func (finder *Finder) setScope(scope Scope) {
	finder.Scope = scope
	finder.Stale = true
	finder.focusNext = true
}

func (finder *Finder) count() int { return finder.source().count(finder) }

func (finder *Finder) refresh(window Window) {
	if !finder.Stale && finder.asked == finder.Query {
		return
	}
	finder.asked = finder.Query
	finder.Stale = false
	finder.selected = 0
	finder.list.Offset = 0
	finder.source().find(finder, window)
}

func (finder *Finder) choose(window Window) {
	if finder.selected < 0 || finder.selected >= finder.count() {
		return
	}
	reference, line := finder.source().chosen(finder, finder.selected)
	finder.Open = false
	window.OpenAt(reference, line)
}

// Build adds the finder over the window while it is open: the field, the list and the footer.
func (finder *Finder) Build(context *ui.Context, window Window) {
	if !finder.Open {
		return
	}
	palette := context.Theme
	look := finder.models.Appearance.Look()
	options := ui.LayerOptions{AlignX: ui.Center, AlignY: ui.Start, Padding: ui.Padding{Top: 64}, Width: ui.Fixed(760)}
	dismissed := context.Modal("finder", options, func() {
		panel := ui.Look{Fill: palette.Surface, Border: look.Chosen, BorderWidth: 1, Radius: finderPanelRadius, Shadow: true}
		context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.Pad(8), Gap: 6}, panel, func() {
			finder.buildPanel(context, window)
		})
	})
	if dismissed {
		finder.Open = false
	}
}

// buildPanel adds what the finder's panel holds, and opens what was chosen in it.
func (finder *Finder) buildPanel(context *ui.Context, window Window) {
	submitted := finder.buildQuery(context, window)
	finder.refresh(window)
	count := finder.count()
	finder.selected = pane.Within(finder.selected, count)
	finder.list.RowHeight = finder.source().rowHeight()
	finder.list.Count = count
	finder.list.Reveal(finder.selected)
	onBar := finder.list.Follow(context, *finder.models.Keys, context.Theme.ScrollStep)
	x, y := context.Pointer()
	if index := finder.list.RowAt(x, y); index >= 0 && !onBar {
		context.SetPointer(ui.PointerHand)
		if finder.models.Keys.Clicked() {
			finder.selected, submitted = index, true
		}
	}
	rows := min(max(count, 1), finder.source().mostRows())
	height := float32(rows) * finder.source().rowHeight()
	context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(height)}, func(area draw2d.Rectangle, drawing *draw2d.List) {
		finder.list.Place(area)
		finder.paint(context, window, drawing)
	})
	finder.buildFooter(context)
	if submitted {
		finder.choose(window)
	}
}

// buildQuery is the field typed in, with the names/content switch on its right; it tells whether Enter was pressed.
func (finder *Finder) buildQuery(context *ui.Context, window Window) bool {
	palette := context.Theme
	look := finder.models.Appearance.Look()
	submitted := false
	pill := ui.Look{Fill: look.Hover.WithAlpha(0.7), Radius: 20, Border: palette.Primary.WithAlpha(0.5), BorderWidth: 1}
	context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(40), Padding: ui.Padding{Left: 14, Right: 5}, Gap: 10, AlignY: ui.Center}, pill, func() {
		icon, placeholder := finder.source().field(finder)
		context.IconSized(icon, 16, palette.InkSoft)
		if finder.focusNext {
			context.FocusField("query")
			finder.focusNext = false
		}
		submitted = context.EntryField("query", &finder.Query, ui.TextFieldOptions{Placeholder: placeholder, Plain: true, Width: ui.Grow()})
		scope := int(finder.Scope)
		if context.IconTabs("finder scope", &scope, []ui.IconTab{
			{Icon: "file-search", Name: "File names (Tab)"}, {Icon: "text-search", Name: "File content (Tab)"},
		}) {
			finder.setScope(Scope(scope))
		}
	})
	return submitted
}

// buildFooter says what was found and the keys, each in a key cap.
func (finder *Finder) buildFooter(context *ui.Context) {
	palette := context.Theme
	quiet := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet}
	context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(30), Padding: ui.PadXY(8, 0), Gap: 6, AlignY: ui.Center}, func() {
		words, note := finder.source().summary(finder)
		context.Text(words, quiet)
		if note != "" {
			context.Text("· "+note, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.Primary})
		}
		context.Spacer()
		for _, hint := range [][2]string{{"↑↓", "choose"}, {"Enter", "open"}, {"Tab", "names or content"}, {"Esc", "close"}} {
			controls.KeyCaps(context, hint[0])
			context.Text(hint[1], quiet)
			context.Box(ui.Layout{Width: ui.Fixed(4)}, nil)
		}
	})
}

// Bindings are the finder's keys while it is open: arrows and page keys move, Tab switches scope.
func (finder *Finder) Bindings() []shortcut.Binding {
	open := func() bool { return finder.Open }
	move := func(rows int) func() {
		return func() { finder.selected += rows }
	}
	return []shortcut.Binding{
		{Action: action.Action{ID: "next", Icon: "arrow-down", Description: "The next one found",
			Applies: open, Do: move(1)}, Keys: []shortcut.Press{shortcut.Chord("Down").Repeating()}},
		{Action: action.Action{ID: "previous", Icon: "arrow-up", Description: "The one found before",
			Applies: open, Do: move(-1)}, Keys: []shortcut.Press{shortcut.Chord("Up").Repeating()}},
		{Action: action.Action{ID: "page-down", Icon: "chevrons-down", Description: "A page of what was found down",
			Applies: open, Do: move(finderRows)}, Keys: []shortcut.Press{shortcut.Chord("PageDown").Repeating()}},
		{Action: action.Action{ID: "page-up", Icon: "chevrons-up", Description: "A page of what was found up",
			Applies: open, Do: move(-finderRows)}, Keys: []shortcut.Press{shortcut.Chord("PageUp").Repeating()}},
		{Action: action.Action{ID: "switch-scope", Icon: "arrow-left-right", Description: "Find by the files' names, or by the text in them",
			Applies: open, Do: func() { finder.setScope(finder.source().tabbed()) }}, Keys: []shortcut.Press{shortcut.Chord("Tab")}},
	}
}
