// Package sidebar is the tree pane: the projects open, their folders and files, the one selected,
// and the keys that move through them.
package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Window is what the sidebar needs from the window it sits in.
type Window interface {
	// Binding is the window's action of an id, with the keys of the profile chosen.
	Binding(id string) shortcut.Binding
	// ModalOpen tells whether a dialog or the finder is over the window, taking the input.
	ModalOpen() bool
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

// DeclarationReader is what reads what files declare under their own names, to show them by it.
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

// LeftOuter is what tells why the language servers leave a project out, for the sidebar to mark
// it, and shows the servers' panel, which lists them.
type LeftOuter interface {
	// LeftOut says why the servers leave a project out; "" when none does.
	LeftOut(project int) string
	Open()
}

// Sidebar is the tree pane: the rows listed, the one selected, and what was opened by hand.
type Sidebar struct {
	models pane.Models
	// Declarations names files by what they declare; nil names them by their file names
	Declarations DeclarationReader
	// LeftOuter marks the projects the servers leave out; nil marks none
	LeftOuter LeftOuter
	// Layouts are the project layouts tried in order, such as language/jvm's; none fits means plain.
	Layouts []tree.Layout
	// listing is the mode on; SetListing finds its powers once
	listing Listing
	powers  listingPowers
	// expanded keeps what was opened or closed by hand; the rest is open only when changes alone are listed
	expanded map[expansionKey]bool
	// trees are the projects' trees, kept until the projects change
	trees treeCache
	// nesting are the plain folders whose trees hold the projects found in them
	nesting map[string]bool
	Rows    []Row
	// decorations change only with the rows; decoratedWithoutStatus says git's status was left out
	decorations            []Decoration
	decoratedWithoutStatus bool
	serverBadges           []string
	anyOpen                bool
	rebuilds               int
	header                 string
	// marks are where each row's marks were painted last, from their left to their right x, so a
	// click or the pointer finds them
	marks    map[markPlace][2]float32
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

// New is a sidebar of the models' workspace with nothing listed yet, which lists the projects at
// its first frame.
func New(models pane.Models) Sidebar {
	return Sidebar{models: models, expanded: map[expansionKey]bool{}, trees: newTreeCache(), Stale: true, Width: 380, list: pane.Scroller{RowHeight: RowHeight}}
}

// Invalidate forgets the trees, as the projects changed, and lists them again at the next frame.
func (sidebar *Sidebar) Invalidate() {
	sidebar.trees.forgetAll()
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

// Listing is what the sidebar asks the mode on: the list's name, its files, and each row's extras.
type Listing interface {
	Name() string      // the sidebar's title
	ChangesOnly() bool // lists only the files the development changed
	Decorate(row Row) Decoration
}

// Headed is a listing with words beside the title, such as "3 of 7 viewed".
type Headed interface {
	Header() string
}

// Presser is a listing whose file rows have a mark to press, such as marking a file as viewed.
type Presser interface {
	// Press acts on a file's mark; moveOn goes on to the next file.
	Press(file workspace.FileReference, moveOn bool)
}

// DeletedHider is a listing that leaves out the files the development deleted.
type DeletedHider interface {
	HidesDeleted() bool
}

// Chooser is a listing with files of its own, such as a search's; projects with none are left out.
type Chooser interface {
	// ListedFiles are the files of a project to list, when the listing chooses them (own).
	ListedFiles(project int) (paths []string, own bool)
	// ProjectOrder is the order of the projects, by index; nil keeps the window's.
	ProjectOrder() []int
}

// listingPowers are what a listing can do besides listing, nil when it cannot, found once per listing.
type listingPowers struct {
	headed  Headed
	presser Presser
	hider   DeletedHider
	chooser Chooser
}

// SetListing makes a listing the one the sidebar lists by, such as the mode turned on.
func (sidebar *Sidebar) SetListing(listing Listing) {
	sidebar.listing = listing
	sidebar.powers = listingPowers{}
	sidebar.powers.headed, _ = listing.(Headed)
	sidebar.powers.presser, _ = listing.(Presser)
	sidebar.powers.hider, _ = listing.(DeletedHider)
	sidebar.powers.chooser, _ = listing.(Chooser)
}

// listsChangesOnly tells whether only changed files are listed: always in a changes mode, else when asked.
func (sidebar *Sidebar) listsChangesOnly() bool {
	return sidebar.listing.ChangesOnly() || sidebar.onlyChanged
}

// OnlyChanged tells whether only the changed files are listed in a mode that lists every file,
// and the projects with none hidden, as SetChangedFilter asked.
func (sidebar *Sidebar) OnlyChanged() bool { return sidebar.onlyChanged }

// SetChangedFilter lists only the changed files, or every file again, in a mode that lists every file.
func (sidebar *Sidebar) SetChangedFilter(on bool) {
	if sidebar.onlyChanged == on {
		return
	}
	sidebar.onlyChanged = on
	sidebar.Stale = true
	sidebar.list.Offset = 0
}

// buildChangedFilter is the button that shows only the projects and files with changes.
func (sidebar *Sidebar) buildChangedFilter(context *ui.Context, window Window) {
	only := window.Binding("only-changes")
	only.Description, only.Icon = "Only the changes: projects and files", "file-diff"
	controls.ActionButton(context, only, sidebar.onlyChanged)
}
