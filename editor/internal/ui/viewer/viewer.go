// Package viewer is the view of one file both modes share: a header naming it, and its text, as
// the changes or as the whole file, with a gutter, folds and marks.
package viewer

import (
	"context"
	"path/filepath"
	"time"

	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/workspace"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Mode is how the view shows a file.
type Mode int

const (
	DiffView Mode = iota // the changes, both sides interleaved
	FileView             // the file as it is now
	UsesView             // the file as it is now, its uses of a name marked and the rest folded
)

// foldContext is how many unchanged lines are kept around a change before the rest is folded.
const foldContext = 3

// Window is what the view needs from the window it sits in.
type Window interface {
	// Binding is the window's action of an id, with the keys of the profile chosen.
	Binding(id string) shortcut.Binding
	Look() theme.Look
	Keys() pane.Keys
	// ModalOpen tells whether a dialog or the finder is over the window, taking the input.
	ModalOpen() bool
	FocusViewer()
	HasProjects() bool
	OpenFolder()
	// Editing tells whether the keyboard is in the file being edited; ReadOnly whether editing is
	// off for every file.
	Editing() bool
	ReadOnly() bool
	// ShowsStatus tells whether git's status is shown; a diff shows its changes either way.
	ShowsStatus() bool
	// Run starts background work under a key, replacing the work under that key still running.
	Run(key string, do func(stop context.Context) func())
}

// Marker is a window that puts a button of its own in the header for a file, such as Viewed.
type Marker interface {
	// FileButton is the button for a file, if it has one; PressFileButton presses it.
	FileButton(file workspace.FileReference) (button Button, shown bool)
	PressFileButton(file workspace.FileReference)
}

// Navigator is a window that knows where names are declared and what they are.
type Navigator interface {
	// GoToDefinition opens where the name at a place of the file open is declared.
	GoToDefinition(place Place)
	// Hover shows what the server says of the name at a place while resting, and stops when not.
	Hover(place Place, resting bool)
}

// Page is a window with something of its own to show while no file is open.
type Page interface {
	// BuildInsteadOfAFile builds it and tells whether it had anything to show.
	BuildInsteadOfAFile(context *ui.Context) bool
}

// Button is a button a mode adds to the header, such as Viewed.
type Button struct {
	Icon, Tip string
	On        bool
}

// codeRowHeight is a line of code, in pixels: 13-pixel text 1.7 times as tall, as roomy as Zed's.
const codeRowHeight float32 = 22

// codeMargin is the room above the first line of code and below the last, in pixels.
const codeMargin float32 = 10

// Viewer is the view of the file open: what it shows, how, where it is scrolled to, and its edits.
type Viewer struct {
	Reference workspace.FileReference
	Project   *project.Project
	path      string // the file's place on disk, worked out once it is opened
	Document  *document.Document
	Request   int // counts the files asked for, so a slow read that was overtaken is dropped
	showing   bool
	savedAt   time.Time

	Mode Mode
	// shown is the mode's presentation; scrollMarks its marks along the scroll bar
	shown       presentation
	scrollMarks barMarks
	// unfolded are the modes that show every unchanged line instead of folding them
	unfolded    map[Mode]bool
	openedFolds map[int]bool // folds opened by hand, by where they start in the diff

	rows []diff.Row                // the diff's rows as shown
	diff []versioncontrol.DiffLine // the diff the rows show: the file's, or the file unchanged for its uses
	// Uses are where the file uses a name searched, by line from 1; nil when no mode searches one
	Uses map[int][]Span
	// useColumns are the Uses in screen columns, tabs counted to their stop: worked out at layout
	useColumns map[int][]Span
	Hunks      []int
	Added      int
	Gone       int
	// Inline are the words that changed inside a replaced line, by row of the diff
	Inline map[int]Span
	// GoTo is a line to show once the file is read; MarkedLine is the line shown that way
	GoTo       int
	GoToColumn int // the character of the line GoTo to put the caret at, from 0
	MarkedLine int
	// Marks are the file view's gutter marks: lines added or changed, and where some were removed
	Marks map[int]diff.Mark
	// Comments are a pull request's comments on the file, by line as it is now (from 1)
	Comments map[int]string

	List     pane.Scroller
	crumbs   kept.Value[crumbsKey, []string]
	markdown bool
	// numbers and foldWords are made once each, as painting needs them every frame
	measuredSize float32
	numbers      map[int]string
	foldWords    map[foldLabel]string
	added, gone  kept.Words[int]
	problem      kept.Words[*document.Document]

	// formatted shows a Markdown file as it reads; formatting is its text laid out last
	formatted  bool
	formatting *formatting

	// Edit is the file being edited, when it can be (see Editable); nil otherwise
	Edit *text.Buffer
	// coloured are the buffer's lines as last coloured, for its version colouredVersion
	coloured        []highlight.Line
	colouredVersion int
	indent          string // what Tab types: a tab, or spaces, as the file indents
	// editedFrom is the file the edits started from: saving checks the disk against it
	editedFrom document.Stamp
	// reopening keeps the view while Reopen reads the file again
	reopening bool
	selecting bool // a press in the code is dragging a selection
	// ColourPause and HoverPause wait before colouring and before a hover; 0 does it at once
	ColourPause time.Duration
	HoverPause  time.Duration
	rest        resting
	// clicked is the code clicked last: what ⌘B and ⌥F7 ask about when there is no caret
	clicked     Place
	clickedSome bool
	// codeLeft and codeWidth are where the code was painted last, to find what a click is on
	codeLeft, codeWidth float32

	codeSize    float32
	zoomWheel   float32 // the wheel turned with Command, not yet a step of zoom
	charWidth   float32
	codeAscent  float32
	codeDescent float32
}

// New makes a view with no file open.
func New() Viewer {
	return Viewer{openedFolds: map[int]bool{}, unfolded: map[Mode]bool{DiffView: true}, codeSize: defaultCodeSize, List: pane.Scroller{RowHeight: codeRowHeight},
		ColourPause: colourPause, HoverPause: hoverPause, shown: wholeFile}
}

// Path is where the file open is on disk; "" when it belongs to no project.
func (view *Viewer) Path() string { return view.path }

// IsOpen tells whether a file is shown.
func (view *Viewer) IsOpen() bool { return view.showing }

// Close stops showing the file.
func (view *Viewer) Close() {
	view.showing = false
	view.Document = nil
	view.Edit = nil
	view.Request++
	view.shown = view.presentationFor()
}

// Start begins showing a file, before its text has been read.
func (view *Viewer) Start(reference workspace.FileReference, project *project.Project) {
	if view.showing && view.Reference == reference && view.Document != nil {
		return
	}
	view.Request++
	if view.Reference != reference || !view.showing {
		view.Edit, view.selecting = nil, false // the same file read again keeps its edits
		view.reopening = false
	}
	view.Reference = reference
	view.markdown = isMarkdownPath(reference.Path)
	view.Project = project
	view.path = ""
	if project != nil {
		view.path = filepath.Join(project.Path, filepath.FromSlash(reference.Path))
	}
	view.MarkedLine = 0
	view.Document = nil
	view.showing = true
	view.openedFolds = map[int]bool{}
	view.List.Offset, view.List.OffsetX = 0, 0
	view.clickedSome = false
	view.shown = view.presentationFor()
}

// Show puts a file's text in the view once it has been read: as its diff when showChanges asks for
// it and the file changed, whole otherwise.
func (view *Viewer) Show(document *document.Document, showChanges bool) {
	keepPlace := view.reopening || (view.Document != nil && view.Document.Path == document.Path)
	view.reopening = false
	view.Document = document
	view.keepEditing()
	if !keepPlace {
		view.formatted, view.formatting = view.IsMarkdown() && len(view.Uses) == 0 && view.GoTo == 0, nil
		view.Mode = FileView
		switch {
		case len(view.Uses) > 0:
			view.Mode = UsesView
		case document.Changed && showChanges:
			view.Mode = DiffView
		}
	}
	view.layOut()
	if view.GoTo > 0 {
		view.RevealLine(view.GoTo)
		return
	}
	if !keepPlace && view.Mode != FileView && len(view.Hunks) > 0 {
		view.List.RevealNearTop(view.Hunks[0])
	}
}

// SetUses gives the uses of the file open, or none, and shows them when the uses view is on.
func (view *Viewer) SetUses(uses map[int][]Span) {
	view.Uses = uses
	if view.Mode == UsesView && len(uses) == 0 {
		view.Mode = FileView
	}
	view.shown = view.presentationFor()
	if view.Document != nil {
		view.layOut()
	}
}

// Reopen opens the file again when its project was read again, as it may have changed, keeping
// where it was scrolled to.
func (view *Viewer) Reopen(path string, open func(file workspace.FileReference)) {
	if view.showing && view.Project != nil && view.Project.Path == path {
		offset, sideways := view.List.Offset, view.List.OffsetX
		view.Document = nil
		view.reopening = true
		open(view.Reference)
		view.List.Offset, view.List.OffsetX = offset, sideways
	}
}

// Build adds the file's text (BuildTitle and BuildButtons name it in the window's bar), or how to
// start when no file is open, unless the window is a Page with something of its own.
func (view *Viewer) Build(context *ui.Context, window Window) {
	look := window.Look()
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, ui.Look{Fill: look.Editor}, func() {
		if !view.showing {
			if page, hasPage := window.(Page); hasPage && page.BuildInsteadOfAFile(context) {
				return
			}
			view.buildEmpty(context, window)
			return
		}
		view.measure(context)
		if view.Formatted() {
			view.buildFormatted(context, window)
			return
		}
		view.List.Margin = codeMargin
		view.List.Count = view.RowCount()
		if !window.ModalOpen() {
			view.followInput(context, window)
		}
		context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func(area draw2d.Rectangle, drawing *draw2d.List) {
			view.List.Place(area)
			view.paint(context, window, drawing)
		})
	})
}

// followInput scrolls, opens a clicked fold, follows a ⌘-clicked name, and places a clicked caret.
func (view *Viewer) followInput(context *ui.Context, window Window) {
	keys := window.Keys()
	view.followZoom(context, keys)
	onBar := view.List.Follow(context, keys, context.Theme.ScrollStep)
	x, y := context.Pointer()
	if view.List.Area.Contains(x, y) && !onBar && !window.ModalOpen() {
		context.SetPointer(ui.PointerText)
	}
	inside := keys.Clicked() && view.List.Area.Contains(x, y)
	if inside {
		window.FocusViewer()
	}
	clicked := inside && !onBar
	if clicked {
		index := view.List.RowAt(x, y)
		if index >= 0 && view.showsRows() && index < len(view.rows) && view.rows[index].IsFold() {
			view.openFold(index)
		}
	}
	if place, found := view.PlaceAt(x, y); clicked && found {
		view.clicked, view.clickedSome = place, true
		if navigator, navigates := window.(Navigator); navigates && keys.Command() {
			navigator.GoToDefinition(place)
			return
		}
	}
	view.hoverAt(context, window, x, y)
	if view.Editable() && !window.ReadOnly() && !onBar {
		view.followPointer(keys, x, y, clicked)
	}
}

// SetMode shows the file as its changes or whole; only a changed file has changes to show.
func (view *Viewer) SetMode(mode Mode) {
	if view.Document == nil || mode == view.Mode || (mode == DiffView && !view.Document.Changed) ||
		(mode == UsesView && len(view.Uses) == 0) {
		return
	}
	view.Mode = mode
	view.layOut()
	view.List.Offset = 0
	if mode != FileView && len(view.Hunks) > 0 {
		view.List.RevealNearTop(view.Hunks[0])
	}
}
