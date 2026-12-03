// Package viewer is the view of one file that every mode shows: its text whole, as its changes or
// as the uses of a name, with a gutter, folds and marks, and its edits. The name above it and the
// buttons that choose how it shows are the title package's.
package viewer

import (
	"path/filepath"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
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
	OpenFolder()
}

// Marker is a mode that puts a button of its own beside a file's name, such as the review's Viewed.
type Marker interface {
	// FileButton is the button for a file, if it has one; Press presses it, moveOn going on to
	// the next file.
	FileButton(file workspace.FileReference) (button Button, shown bool)
	Press(file workspace.FileReference, moveOn bool)
}

// Navigator knows where names are declared and what they are.
type Navigator interface {
	// GoToDefinition opens where the name at a place of the file open is declared.
	GoToDefinition(place Place)
	// Hover shows what the server says of the name at a place while resting, and stops when not.
	Hover(place Place, resting bool)
}

// Button is a button a mode adds beside a file's name, such as Viewed.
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
	models    pane.Models
	Reference workspace.FileReference
	Project   *project.Project
	// Path is the file's place on disk, worked out once it is opened; "" when it belongs to no project
	Path     string
	Document *document.Document
	Request  int // counts the files asked for, so a slow read that was overtaken is dropped
	showing  bool

	Mode   Mode
	layout layout
	folds  folds

	// Uses are where the file uses a name searched, by line from 1; nil when no mode searches one
	Uses  map[int][]diff.Span
	Hunks []int
	Added int
	Gone  int
	// Inline are the words that changed inside a replaced line, by row of the diff
	Inline map[int]diff.Span
	// GoTo is a line to show once the file is read; MarkedLine is the line shown that way
	GoTo       int
	GoToColumn int // the character of the line GoTo to put the caret at, from 0
	MarkedLine int
	// Marks are the file view's gutter marks: lines added or changed, and where some were removed
	Marks map[int]diff.Mark
	// Comments are a pull request's comments on the file, by line as it is now (from 1)
	Comments map[int]string

	List    pane.Scroller
	labels  labels
	problem kept.Value[*document.Document, string]

	// Markdown shows a Markdown file as it reads
	Markdown Markdown

	// Editing is the file being edited, when it can be (see Editable)
	Editing Editing
	// reopening keeps the view while Reopen reads the file again
	reopening bool
	// HoverPause waits before a hover; 0 asks at once
	HoverPause time.Duration
	// Page builds what shows while no file is open, and tells whether it had anything; nil for
	// nothing, as the window sets it from the mode on
	Page func(context *ui.Context) bool
	// Navigator follows the names of the code clicked or rested on; nil follows none
	Navigator Navigator
	// StatusShown tells whether git's status is shown outside a diff, as the sidebar shows it; nil shows none
	StatusShown func() bool
	hover       hover
	// clicked is the code clicked last: what ⌘B and ⌥F7 ask about when there is no caret
	clicked     Place
	clickedSome bool
	code        codeOnScreen
	font        codeFont
}

// New makes a view with no file open, of the models' workspace.
func New(models pane.Models) Viewer {
	return Viewer{models: models, folds: folds{opened: map[int]bool{}, unfolded: map[Mode]bool{DiffView: true}}, font: codeFont{size: defaultCodeSize}, List: pane.Scroller{RowHeight: codeRowHeight},
		Editing: Editing{ColourPause: colourPause}, HoverPause: hoverPause, layout: layout{shown: wholeFile}}
}

// IsOpen tells whether a file is shown.
func (view *Viewer) IsOpen() bool { return view.showing }

// Close stops showing the file.
func (view *Viewer) Close() {
	view.showing = false
	view.Document = nil
	view.Editing.stop()
	view.Request++
	view.layOut()
}

// Start begins showing a file, before its text has been read.
func (view *Viewer) Start(reference workspace.FileReference, project *project.Project) {
	if view.showing && view.Reference == reference && view.Document != nil {
		return
	}
	view.Request++
	if view.Reference != reference || !view.showing {
		view.Editing.stop() // the same file read again keeps its edits
		view.code.selecting = false
		view.reopening = false
	}
	view.Reference = reference
	view.Markdown.file = isMarkdownPath(reference.Path)
	view.Project = project
	view.Path = ""
	if project != nil {
		view.Path = filepath.Join(project.Path, filepath.FromSlash(reference.Path))
	}
	view.MarkedLine = 0
	view.Document = nil
	view.showing = true
	view.folds.opened = map[int]bool{}
	view.List.Offset, view.List.OffsetX = 0, 0
	view.clickedSome = false
	view.layOut()
}

// Show puts a file's text in the view once it has been read: as its uses when it has some, as its
// diff when showChanges asks for it and the file changed, whole otherwise. The same file read
// again keeps how it shows.
func (view *Viewer) Show(document *document.Document, showChanges bool) {
	keepPlace := view.reopening || (view.Document != nil && view.Document.Path == document.Path)
	view.reopening = false
	view.Document = document
	view.Editing.keep(document)
	if !keepPlace {
		view.Markdown.on, view.Markdown.laidOut = view.Markdown.file && len(view.Uses) == 0 && view.GoTo == 0, nil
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
func (view *Viewer) SetUses(uses map[int][]diff.Span) {
	view.Uses = uses
	if view.Mode == UsesView && len(uses) == 0 {
		view.Mode = FileView
	}
	view.layOut()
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

// Build adds the file's text, or how to start when no file is open, unless Page has something of
// its own to show. The file's name and buttons are drawn above it, by the title package.
func (view *Viewer) Build(context *ui.Context, window Window) {
	look := view.models.Appearance.Look()
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, ui.Look{Fill: look.Editor}, func() {
		if !view.showing {
			if view.Page != nil && view.Page(context) {
				return
			}
			buildEmpty(context, window, len(view.models.Workspace.Projects))
			return
		}
		view.font.measure(context)
		if !view.models.Keyboard.Covered() {
			if steps := view.font.zoomSteps(*view.models.Keys, view.List.Area.Contains(context.Pointer())); steps != 0 {
				view.Zoom(steps)
			}
		}
		if view.Formatted() {
			view.buildFormatted(context, window)
			return
		}
		view.List.Margin = codeMargin
		view.List.Count = view.RowCount()
		if !view.models.Keyboard.Covered() {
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
	keys := *view.models.Keys
	onBar := view.List.Follow(context, keys, context.Theme.ScrollStep)
	x, y := context.Pointer()
	if view.List.Area.Contains(x, y) && !onBar && !view.models.Keyboard.Covered() {
		context.SetPointer(ui.PointerText)
	}
	inside := keys.Clicked() && view.List.Area.Contains(x, y)
	if inside {
		view.models.Keyboard.Focus = pane.ViewerFocus
	}
	clicked := inside && !onBar
	if clicked {
		index := view.List.RowAt(x, y)
		if view.layout.isFold(index) {
			view.folds.opened[view.layout.rows[index].FoldStart] = true
			view.layOut()
		}
	}
	if place, found := view.placeAt(x, y); clicked && found {
		view.clicked, view.clickedSome = place, true
		if view.Navigator != nil && keys.Command() {
			view.Navigator.GoToDefinition(place)
			return
		}
	}
	view.hoverAt(context, window, x, y)
	if view.Editable() && !view.models.Keyboard.ReadOnly && !onBar {
		view.code.followPointer(keys, &view.List, view.Editing.Buffer, x, y, clicked)
	}
}

// SetMode shows the file whole, as its changes or as its uses; only a changed file has changes to
// show, and only a file with uses has uses.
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
