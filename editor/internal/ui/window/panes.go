package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// The window has every power the panes may look for: a name changed on either side would
// otherwise leave the power out without a word.
var (
	_ viewer.Marker             = (*Window)(nil)
	_ usesearch.Host            = (*Window)(nil)
	_ navigation.Host           = (*Window)(nil)
	_ sidebar.DeclarationReader = (*Window)(nil)
	_ sidebar.ServerFiles       = (*Window)(nil)
)

// What the panes ask of the window: each pane declares the little it needs as an interface.

// FocusViewer gives the keyboard to the file's view.
func (application *Window) FocusViewer() { application.focus = viewerPane }

// Projects are the repositories open, in the order the sidebar lists them.
func (application *Window) Projects() []*project.Project { return application.workspace.Projects }

// Candidates are every file the finder can find by name.
func (application *Window) Candidates() []finder.Candidate { return application.candidates }

// Searchable tells whether the finder's content search looks in a project.
func (application *Window) Searchable(index int) bool {
	project := application.workspace.Projects[index]
	return project.Loaded && !application.Hidden(project) && application.inScope(workspace.FileReference{Project: index})
}

// OpenAt opens a file at a line, shows it in the sidebar and gives it the keyboard.
func (application *Window) OpenAt(file workspace.FileReference, line int) {
	application.OpenFileAt(file, line)
	application.sidebar.RevealFile(application, file)
	application.focus = viewerPane
}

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

// Loading tells whether projects are being read.
func (application *Window) Loading() bool { return application.workspace.Reading() > 0 }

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
		application.folder.Show(project, application.workspace.Projects[project].Name, folder)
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
func (application *Window) Toast(words string) { application.toast.Say(words) }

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

// ShowServerFiles lists the files language servers wrote in a project in the finder's panel, to
// open any of them.
func (application *Window) ShowServerFiles(project int) {
	if project < 0 || project >= len(application.workspace.Projects) {
		return
	}
	var files []finder.Use
	for _, file := range application.workspace.Projects[project].ServerFiles {
		// the reader cannot tell who wrote a file outside it: it says what it saw
		note := "new while " + file.Server + " ran: by it, or by you outside the reader"
		if file.Existed {
			note = "changed while " + file.Server + " ran: by it, or by you outside the reader"
		}
		files = append(files, finder.Use{Project: project, Path: file.Path, Line: 1, Text: note})
	}
	application.finder.ShowUses(application, "the files servers wrote", files)
}
