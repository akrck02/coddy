// Package sidebar is the tree pane: the projects open, their folders and files, the one selected,
// and the keys that move through them.
package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Window is what the sidebar needs from the window it sits in.
type Window interface {
	// Binding is the window's action of an id, with the keys of the profile chosen.
	Binding(id string) shortcut.Binding
	Look() theme.Look
	Keys() pane.Keys
	// ModalOpen tells whether a dialog or the finder is over the window, taking the input.
	ModalOpen() bool
	Projects() []*project.Project
	// ProjectIndex is a project's place in Projects, by its path; -1 when it is not open.
	ProjectIndex(path string) int
	// Hidden tells whether a project is left out: one with no changes, while only those are shown.
	Hidden(project *project.Project) bool
	ShowEveryProject()
	OpenFile(file workspace.FileReference)
	// ExploreFolder shows a folder chosen in the sidebar in the file's place, "" a project's top.
	ExploreFolder(project int, folder string)
	// OpenedFile is the file the viewer shows, if any.
	OpenedFile() (workspace.FileReference, bool)
	IsOpened(file workspace.FileReference) bool
	// Unsaved tells whether a file has edits not saved.
	Unsaved(file workspace.FileReference) bool
	FocusViewer()
	FocusSidebar()
	SidebarFocused() bool
	// ListEveryFile turns to a mode that lists every file, to show one that did not change.
	ListEveryFile()
	// Loading tells whether projects are being read.
	Loading() bool
}

// DeclarationReader is a window that reads what files declare under their own names, to show them by it.
type DeclarationReader interface {
	// Declaration is what a file declares, read in the background the first time it is asked for;
	// false until it is read, or when it declares nothing under its name.
	Declaration(file workspace.FileReference) (tree.Declaration, bool)
	ReadingDeclarations() bool
}

// ServerFiles is a window whose language servers wrote files of their own in projects.
type ServerFiles interface {
	// ShowServerFiles lists the files the servers wrote in a project, to open any of them.
	ShowServerFiles(project int)
}

// Sidebar is the tree pane: the rows listed, the one selected, and what was opened by hand.
type Sidebar struct {
	// Layouts are the project layouts tried in order, such as language/jvm's; none fits means plain.
	Layouts []tree.Layout
	// listing is the mode on; SetListing finds its powers once
	listing Listing
	powers  listingPowers
	// expanded keeps what was opened or closed by hand; the rest is open only when changes alone are listed
	expanded map[expansionKey]bool
	// trees are kept until the projects change; filters are those whose trees are kept, oldest first
	trees map[treeKey]*tree.Folder
	// nesting are the plain folders whose trees hold the projects found in them
	nesting map[string]bool
	filters []string
	Rows    []Row
	// decorations change only with the rows; decoratedWithoutStatus says git's status was left out
	decorations            []Decoration
	decoratedWithoutStatus bool
	serverBadges           []string
	anyOpen                bool
	rebuilds               int
	header                 string
	// badges and leftOut are where each project's badge and left-out mark were painted last, by row
	badges   map[int][2]float32
	leftOut  map[int][2]float32
	Stale    bool
	Selected int
	list     pane.Scroller
	Width    float32
	// Entered is the path of the project the sidebar is in, listed alone; empty lists every project.
	Entered string
	// onlyChanged lists only changed files in a mode that lists every file, and hides projects with none
	onlyChanged bool
	// HidesStatus leaves out how files changed in the modes that list every file, so git does not draw the eye
	HidesStatus bool
	// Filter lists only paths holding each of its words, any case; FilterAsked focuses its field next frame.
	Filter      string
	FilterAsked bool
}

// New is a sidebar with nothing listed yet, which lists the projects at its first frame.
func New() Sidebar {
	return Sidebar{expanded: map[expansionKey]bool{}, trees: map[treeKey]*tree.Folder{}, Stale: true, Width: 380, list: pane.Scroller{RowHeight: RowHeight}}
}

// Invalidate forgets the trees, as the projects changed, and lists them again at the next frame.
func (sidebar *Sidebar) Invalidate() {
	sidebar.trees = map[treeKey]*tree.Folder{}
	sidebar.filters = sidebar.filters[:0]
	sidebar.Stale = true
}

// RowHeight leaves air around each name: a tree of hundreds of files is read for long.
const RowHeight float32 = 28

const (
	indentWidth   float32 = 14
	treeIconSize  float32 = 15
	sidebarMargin float32 = 10
)

// Build adds the sidebar: a header naming the mode, and the rows.
func (sidebar *Sidebar) Build(context *ui.Context, window Window) {
	if sidebar.Stale {
		sidebar.Rebuild(window)
	}
	palette := context.Theme
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, ui.Look{Fill: palette.Surface}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(40), Padding: ui.PadXY(headerPadding, 0), Gap: headerGap, AlignY: ui.Center}, func() {
			if sidebar.Entered != "" {
				sidebar.buildEnteredHeader(context, window)
				return
			}
			sidebar.buildHeader(context, window)
		})
		sidebar.buildFilter(context, window)
		sidebar.list.RowHeight = RowHeight
		sidebar.list.Count = len(sidebar.Rows)
		if !window.ModalOpen() {
			sidebar.followPointer(context, window)
		}
		context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func(area draw2d.Rectangle, drawing *draw2d.List) {
			sidebar.list.Place(area)
			sidebar.paint(context, window, drawing)
		})
	})
}

// Rebuilds counts the times the rows were made, so what is worked out from them can be kept until it grows.
func (sidebar *Sidebar) Rebuilds() int { return sidebar.rebuilds }
