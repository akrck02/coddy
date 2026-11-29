package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	ui "github.com/akrck02/go-ui"
)

// newSidebar is the sidebar as the settings start it: its filter of changes and git's status.
func newSidebar(settings Settings) sidebar.Sidebar {
	made := sidebar.New()
	made.SetChangedFilter(settings.OnlyChanged)
	made.HidesStatus = settings.HidesStatus
	made.Layouts = settings.Layouts
	return made
}

// HidesStatus tells whether git's status is left out of the sidebar, to remember it.
func (application *Window) HidesStatus() bool { return application.sidebar.HidesStatus }

// ShowsStatus tells whether git's status is shown now, in the sidebar and the file open: unless
// it is hidden, and always in a mode that lists only the changes.
func (application *Window) ShowsStatus() bool { return application.sidebar.ShowsStatus() }

// OnlyChanged tells whether only the projects with changes are shown, to remember it.
func (application *Window) OnlyChanged() bool { return application.onlyChanged }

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

// SidebarFolded tells whether the sidebar is folded away, to start so the next time.
func (application *Window) SidebarFolded() bool { return application.sidebarFolded }

// FocusSidebar gives the keyboard to the sidebar.
func (application *Window) FocusSidebar() { application.focus = sidebarPane }

// SidebarFocused tells whether the sidebar has the keyboard.
func (application *Window) SidebarFocused() bool { return application.focus == sidebarPane }

// Hidden tells whether a project is left out of the lists.
func (application *Window) Hidden(project *project.Project) bool {
	return application.hidden(project)
}

// ShowEveryProject shows the projects with no changes again.
func (application *Window) ShowEveryProject() { application.setOnlyChanged(false) }
