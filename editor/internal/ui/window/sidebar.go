package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	ui "github.com/akrck02/go-ui"
)

// newSidebar is the sidebar as the settings start it: its filter of changes and git's status.
func newSidebar(settings Settings, models pane.Models) sidebar.Sidebar {
	made := sidebar.New(models, settings.Layouts)
	made.SetChangedFilter(settings.OnlyChanged)
	made.HidesStatus = settings.HidesStatus
	return made
}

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

// buildFoldButton is the rail's button that folds the sidebar away, or brings it back.
func (sidebarFold *fold) buildButton(context *ui.Context, fold shortcut.Binding) {
	fold.Description, fold.Icon = "Hide the sidebar", "panel-left-close"
	if sidebarFold.folded {
		fold.Description, fold.Icon = "Show the sidebar", "panel-left-open"
	}
	controls.ActionButton(context, fold, false)
}

// ShowEveryProject shows the projects with no changes again.
func (application *Window) ShowEveryProject() { application.setOnlyChanged(false) }

// fold is whether the sidebar is folded away, and where the keyboard was in the last frame, to
// bring the sidebar back when the keyboard goes to it.
type fold struct {
	folded bool
	before pane.Focus
}

// toggle folds the sidebar away, the file open taking its room and the keyboard, or brings it
// back with the keyboard in it.
func (sidebarFold *fold) toggle(focus *pane.Focus, fileOpen bool) {
	sidebarFold.folded = !sidebarFold.folded
	if !sidebarFold.folded {
		*focus = pane.SidebarFocus
	} else if fileOpen {
		*focus = pane.ViewerFocus
	}
	sidebarFold.before = *focus
}

// followKeyboard brings the folded sidebar back when the keyboard has just gone to it.
func (sidebarFold *fold) followKeyboard(focus pane.Focus) {
	if sidebarFold.folded && focus == pane.SidebarFocus && sidebarFold.before != pane.SidebarFocus {
		sidebarFold.folded = false
	}
	sidebarFold.before = focus
}
