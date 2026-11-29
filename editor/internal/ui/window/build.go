package window

import (
	"time"

	"github.com/akrck02/coddy/editor/internal/ui/servers"
	ui "github.com/akrck02/go-ui"
)

// Build describes the whole window for a frame; give it to window.Run.
func (application *Window) Build(context *ui.Context) {
	if !application.themeSet {
		application.applyTheme(context)
		application.themeSet = true
	}
	application.keys = application.tap.Keys()
	application.frame = context
	windowOpen.Store(true)
	application.work.Take()
	application.readDeclarations()
	application.typeInTheFile(context, application.handleKeys(context))
	application.unfoldForTheKeyboard()
	application.servers.Serve(application.servedFile())
	application.uses.Advance()

	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Background}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func() {
			application.buildPanes(context)
		})
		context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: context.Theme.Line}, nil)
		application.buildStatusBar(context)
	})

	application.buildOverlays(context)
	application.buildNotes(context)
	application.pointerX, application.pointerY = context.Pointer()
	if application.toast.Build(context, time.Now()) {
		return
	}
	if waiting := application.waiting; waiting != nil && !waiting.Ready() {
		context.Toast(servers.WaitingWords(waiting, time.Now()), false)
	}
}

// buildPanes lays the mode rail, the sidebar (unless it is folded away) and the viewer side by side,
// the rail and the sidebar from the top of the window, the title bar over the viewer alone.
func (application *Window) buildPanes(context *ui.Context) {
	application.buildModeRail(context)
	context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Line}, nil)
	if application.settingsScreen.Open {
		application.settingsScreen.Build(context, application)
		return
	}
	if !application.sidebarFolded {
		application.buildSidebar(context)
	}
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, func() {
		application.buildTitleBar(context)
		context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: context.Theme.Line}, nil)
		cover := application.powers.cover
		switch {
		case cover != nil && cover.BuildOverViewer(context):
		case application.folder.shown:
			application.folder.build(context)
		default:
			application.viewer.Build(context, application)
		}
	})
}

// viewerWidth is the width right of the rail and the sidebar: the title bar's.
func (application *Window) viewerWidth(windowWidth float32) float32 {
	width := windowWidth - modeRailWidth - 1
	if !application.sidebarFolded {
		width -= application.sidebar.Width + 1
	}
	return max(width, 0)
}
