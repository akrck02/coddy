package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// The window has every power the panes may look for: a name changed on either side would
// otherwise leave the power out without a word.
var (
	_ viewer.Marker             = (*Window)(nil)
	_ viewer.Navigator          = (*Window)(nil)
	_ viewer.Page               = (*Window)(nil)
	_ sidebar.DeclarationReader = (*Window)(nil)
	_ sidebar.ServerFiles       = (*Window)(nil)
	_ sidebar.LeftOuter         = (*Window)(nil)
)

// What the panes ask of the window: each pane declares the little it needs as an interface.

// Look is how the window is painted now, light or dark.
func (application *Window) Look() theme.Look { return application.look }

// Keys is what the keyboard and mouse did in this frame.
func (application *Window) Keys() pane.Keys { return application.keys }

// HasProjects tells whether any repository is open.
func (application *Window) HasProjects() bool { return len(application.workspace.Projects) > 0 }

// FocusViewer gives the keyboard to the file's view.
func (application *Window) FocusViewer() { application.focus = viewerPane }

// BuildInsteadOfAFile shows what the mode that is on shows while no file is open, if anything.
func (application *Window) BuildInsteadOfAFile(context *ui.Context) bool {
	page := application.powers.page
	return page != nil && page.BuildInsteadOfAFile(context)
}

// Projects are the repositories open, in the order the sidebar lists them.
func (application *Window) Projects() []*project.Project { return application.workspace.Projects }

// Candidates are every file the finder can find by name.
func (application *Window) Candidates() []finder.Candidate { return application.candidates }

// Searchable tells whether the finder's content search looks in a project.
func (application *Window) Searchable(index int) bool {
	project := application.workspace.Projects[index]
	return project.Loaded && !application.hidden(project) && application.inScope(workspace.FileReference{Project: index})
}

// WorkingTree tells whether the changes not committed yet count.
func (application *Window) WorkingTree() bool { return application.workspace.WorkingTree }

// Run starts background work under a key, replacing the work under that key still running.
func (application *Window) Run(key string, do func(stop context.Context) func()) {
	application.work.Run(key, do)
}

// Cancel stops the work under a key, if any.
func (application *Window) Cancel(key string) { application.work.Cancel(key) }

// Read reads a repository once one of the few readers is free.
func (application *Window) Read(stop context.Context, reading func()) bool {
	return application.work.Read(stop, reading)
}

// OpenAt opens a file at a line, shows it in the sidebar and gives it the keyboard.
func (application *Window) OpenAt(file workspace.FileReference, line int) {
	application.openFileAt(file, line)
	application.sidebar.RevealFile(application, file)
	application.focus = viewerPane
}

// ProjectIndex is a project's place in Projects, by its path; -1 when it is not open.
func (application *Window) ProjectIndex(path string) int { return application.projectIndex(path) }

// OpenFile shows a file in the viewer.
func (application *Window) OpenFile(file workspace.FileReference) { application.openFile(file) }

// OpenedFile is the file the viewer shows, if any.
func (application *Window) OpenedFile() (workspace.FileReference, bool) {
	return application.viewer.Reference, application.viewer.IsOpen()
}

// IsOpened tells whether the viewer shows a file.
func (application *Window) IsOpened(file workspace.FileReference) bool {
	return application.viewer.IsOpen() && application.viewer.Reference == file
}

// Declaration is what a file declares under its own name, once read.
func (application *Window) Declaration(file workspace.FileReference) (tree.Declaration, bool) {
	return application.declaration(file)
}

// Loading tells whether projects are being read.
func (application *Window) Loading() bool { return application.loading > 0 }

// ReadingDeclarations tells whether what files declare is being read.
func (application *Window) ReadingDeclarations() bool { return len(application.declarationsWanted) > 0 }

// FileButton is the viewer header's button for a file, from the mode on; none when it has none.
func (application *Window) FileButton(file workspace.FileReference) (viewer.Button, bool) {
	if owner := application.powers.button; owner != nil {
		return owner.FileButton(file)
	}
	return viewer.Button{}, false
}

// PressFileButton presses the header's button for the file open, moving on as a reviewer would.
func (application *Window) PressFileButton(file workspace.FileReference) {
	owner := application.powers.button
	if owner == nil {
		return
	}
	if _, shown := owner.FileButton(file); shown {
		owner.Press(file, true)
	}
}

// ListEveryFile turns to the first mode that lists every file. It is asked by the sidebar while
// it reveals a file, so it only changes what the sidebar lists; the sidebar goes on revealing.
func (application *Window) ListEveryFile() {
	for _, each := range application.modes {
		if !each.ChangesOnly() {
			application.turnOn(each)
			application.sidebar.Stale = true
			return
		}
	}
}

// ChangedFiles are the files the development changed, in the order n goes through them.
func (application *Window) ChangedFiles() []workspace.FileReference { return application.changedOrder }

// Shows tells whether a file is in the project entered, if any.
func (application *Window) Shows(file workspace.FileReference) bool { return application.inScope(file) }

// Reveal opens a file and shows it in the sidebar.
func (application *Window) Reveal(file workspace.FileReference) {
	application.openFile(file)
	application.sidebar.RevealFile(application, file)
}

// ExploreFolder shows a hint in the viewer to choose a file of a folder; "" is a project's top.
func (application *Window) ExploreFolder(project int, folder string) {
	if project < len(application.workspace.Projects) {
		application.folder.show(project, application.workspace.Projects[project].Name, folder)
	}
}

// RevealFolder shows a folder of a project in the sidebar, with the keyboard, and brings the
// sidebar back if it was folded away.
func (application *Window) RevealFolder(project int, folder string) {
	application.sidebar.RevealFolder(application, project, folder)
	application.focus = sidebarPane
}

// Target is the file a key acts on: the one selected in the sidebar while it has the keyboard,
// else the one open. inViewer tells whether it is the one open, or the viewer has the keyboard.
func (application *Window) Target() (file workspace.FileReference, inViewer bool, found bool) {
	switch {
	case application.focus == sidebarPane:
		if row, ok := application.sidebar.SelectedRow(); ok && row.Kind == sidebar.FileRow {
			file, found = workspace.FileReference{Project: row.Project, Path: row.Path}, true
		} else if application.viewer.IsOpen() {
			file, found = application.viewer.Reference, true
		}
	case application.viewer.IsOpen():
		file, found = application.viewer.Reference, true
	}
	opened := application.viewer.IsOpen() && application.viewer.Reference == file
	return file, found && (application.focus == viewerPane || opened), found
}

// Toast shows a short note at the bottom of the window.
func (application *Window) Toast(words string) { application.toast = words }

func (application *Window) toggleFocus() {
	if application.focus == sidebarPane && application.viewer.IsOpen() {
		application.focus = viewerPane
		return
	}
	application.focus = sidebarPane
}

func (application *Window) toggleView() {
	view := &application.viewer
	switch {
	case view.Mode != viewer.FileView:
		view.SetMode(viewer.FileView)
	case len(view.Uses) > 0:
		view.SetMode(viewer.UsesView)
	default:
		view.SetMode(viewer.DiffView)
	}
}
