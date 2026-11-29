package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// newSidebar is the sidebar as the settings start it: its filter of changes and git's status.
func newSidebar(settings Settings, models pane.Models) sidebar.Sidebar {
	made := sidebar.New(models)
	made.SetChangedFilter(settings.OnlyChanged)
	made.HidesStatus = settings.HidesStatus
	made.Layouts = settings.Layouts
	return made
}

// ShowsStatus tells whether git's status is shown now, in the sidebar and the file open: unless
// it is hidden, and always in a mode that lists only the changes.
func (application *Window) ShowsStatus() bool { return application.sidebar.ShowsStatus() }

// OnlyChanged tells whether only the projects with changes are shown, to remember it.
func (application *Window) OnlyChanged() bool { return application.sidebar.OnlyChanged() }

// buildSidebar is the sidebar, as wide as it was left, with the line after it.
func (application *Window) buildSidebar(context *ui.Context) {
	// at most two fifths of the window, so the code keeps its room in a narrow one
	windowWidth, _ := context.Size()
	widest := min(max(windowWidth*0.4, 220), 720)
	application.sidebar.Width = min(application.sidebar.Width, widest)
	context.Resizable("sidebar", ui.RightSide, &application.sidebar.Width, 220, widest,
		ui.Layout{Direction: ui.Vertical, Height: ui.Grow()}, func() {
			application.sidebar.Build(context, application)
		})
	context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Line}, nil)
}

// toggleSidebar folds the sidebar away, the file taking its room and the keyboard, or brings it
// back with the keyboard in it.
func (application *Window) toggleSidebar() {
	application.sidebarFolded = !application.sidebarFolded
	if !application.sidebarFolded {
		application.focus = sidebarPane
	} else if application.viewer.IsOpen() {
		application.focus = viewerPane
	}
	application.focusBefore = application.focus
}

// unfoldForTheKeyboard brings the folded sidebar back when the keyboard has just gone to it.
func (application *Window) unfoldForTheKeyboard() {
	if application.sidebarFolded && application.focus == sidebarPane && application.focusBefore != sidebarPane {
		application.sidebarFolded = false
	}
	application.focusBefore = application.focus
}

// buildFoldButton is the rail's button that folds the sidebar away, or brings it back.
func (application *Window) buildFoldButton(context *ui.Context) {
	fold := application.Binding("toggle-sidebar")
	fold.Description, fold.Icon = "Hide the sidebar", "panel-left-close"
	if application.sidebarFolded {
		fold.Description, fold.Icon = "Show the sidebar", "panel-left-open"
	}
	controls.ActionButton(context, fold, false)
}

// FocusSidebar gives the keyboard to the sidebar.
func (application *Window) FocusSidebar() { application.focus = sidebarPane }

// SidebarFocused tells whether the sidebar has the keyboard.
func (application *Window) SidebarFocused() bool { return application.focus == sidebarPane }

// ShowEveryProject shows the projects with no changes again.
func (application *Window) ShowEveryProject() { application.setOnlyChanged(false) }

// headSize is how much of a file is read to find what it declares; it nearly always fits.
const headSize = 24 * 1024

// Declaration is what a file declares under its own name, once read; a file not read yet is asked for.
func (application *Window) Declaration(reference workspace.FileReference) (tree.Declaration, bool) {
	project := application.workspace.Projects[reference.Project]
	reader := application.settings.Declarations
	if reader == nil || !reader.Reads(reference.Path) {
		return tree.Declaration{}, false
	}
	if change, changed := project.ChangeOf(reference.Path); changed && change.Status == versioncontrol.Deleted {
		return tree.Declaration{}, false // not on disk to read
	}
	if declared, known := application.workspace.Declared(project.Path, reference.Path); known {
		return declared, declared.Letter != ""
	}
	if application.settings.Synchronous { // one frame only: read it now
		declared := readDeclaration(reader, project.Path, reference.Path)
		application.workspace.KeepDeclaration(project.Path, reference.Path, declared)
		return declared, declared.Letter != ""
	}
	application.workspace.KeepDeclaration(project.Path, reference.Path, tree.Declaration{})
	application.declarationsWanted = append(application.declarationsWanted, reference)
	return tree.Declaration{}, false
}

// readDeclaration reads the start of a file on disk and what it declares; none when unreadable.
func readDeclaration(reader tree.Declarations, folder, path string) tree.Declaration {
	content, err := versioncontrol.ReadOnDisk(folder, path)
	if err != nil {
		return tree.Declaration{} // a file gone or unreadable shows as a plain file
	}
	declared, _ := reader.Declared(path, content[:min(len(content), headSize)]) // none is the zero Declaration
	return declared
}

// readDeclarations reads, on another goroutine, the files whose declaration the last frame asked for.
func (application *Window) readDeclarations() {
	if len(application.declarationsWanted) == 0 {
		return
	}
	wanted := application.declarationsWanted
	application.declarationsWanted = nil
	reader := application.settings.Declarations
	paths := make([]string, len(wanted))
	for index, reference := range wanted {
		paths[index] = application.workspace.Projects[reference.Project].Path
	}
	application.work.Run("", func(context.Context) func() {
		declared := make([]tree.Declaration, len(wanted))
		for index, reference := range wanted {
			declared[index] = readDeclaration(reader, paths[index], reference.Path)
		}
		return func() {
			for index, reference := range wanted {
				application.workspace.KeepDeclaration(paths[index], reference.Path, declared[index])
			}
		}
	})
}
