package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/moderail"
	"github.com/akrck02/coddy/editor/internal/ui/notes"
	"github.com/akrck02/coddy/editor/internal/ui/titlebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/ui/viewer/title"
	"time"

	"github.com/akrck02/coddy/editor/internal/ui/servers"
	"github.com/akrck02/coddy/editor/internal/ui/statusbar"
	ui "github.com/akrck02/go-ui"
)

// Build describes the whole window for a frame; give it to window.Run.
func (application *Window) Build(context *ui.Context) {
	if !application.themeSet {
		context.Theme = application.appearance.Look().Theme
		application.themeSet = true
	}
	application.keys = application.tap.Keys()
	application.frame = context
	windowOpen.Store(true)
	application.work.Take()
	if application.declarations != nil {
		application.declarations.ReadWanted()
	}
	application.typeInTheFile(context, application.handleKeys(context))
	application.sidebarFold.followKeyboard(application.focus)
	application.servers.Serve(application.viewer.ServedFile())
	application.uses.Advance()

	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Background}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func() {
			application.buildPanes(context)
		})
		context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: context.Theme.Line}, nil)
		application.buildStatusBar(context)
	})

	application.overlays.build(context)
	application.buildNotes(context)
	application.navigator.PointAt(context.Pointer())
	if application.toast.Build(context, time.Now()) {
		return
	}
	if waiting := application.waiting.Server(); waiting != nil {
		context.Toast(servers.WaitingWords(waiting, time.Now()), false)
	}
}

// buildPanes lays the mode rail, the sidebar (unless it is folded away) and the viewer side by side,
// the rail and the sidebar from the top of the window, the title bar over the viewer alone.
func (application *Window) buildPanes(context *ui.Context) {
	application.buildModeRail(context)
	context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Grow()}, ui.Look{Fill: context.Theme.Line}, nil)
	if application.settingsScreen.Open {
		application.settingsScreen.Build(context)
		return
	}
	if !application.sidebarFold.folded {
		application.buildSidebar(context)
	}
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, func() {
		application.buildTitleBar(context)
		context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: context.Theme.Line}, nil)
		cover := application.powers.cover
		switch {
		case cover != nil && cover.BuildOverViewer(context):
		case application.folder.Shown:
			application.folder.Build(context)
		default:
			application.viewer.Build(context, application)
		}
	})
}

// viewerWidth is the width right of the rail and the sidebar: the title bar's.
func viewerWidth(windowWidth, sidebarWidth float32, sidebarFolded bool) float32 {
	width := windowWidth - moderail.Width - 1
	if !sidebarFolded {
		width -= sidebarWidth + 1
	}
	return max(width, 0)
}

// overlay is a dialog or panel drawn over the window, which takes the input while it is open.
// Adding one means adding it to overlaysOf: the frame draws it and ModalOpen knows of it.
type overlay struct {
	open  func() bool
	build func(context *ui.Context)
}

// overlays are the window's overlays in the order they are drawn, the last one on top.
type overlays []overlay

// overlaysOf lists the window's overlays.
func overlaysOf(application *Window) overlays {
	return overlays{
		{func() bool { return application.finder.Open }, func(context *ui.Context) { application.finder.Build(context, application) }},
		{func() bool { return application.base.Open }, application.buildBaseDialog},
		{application.pluginMenu.DialogOpen, application.pluginMenu.BuildDialog},
		{application.serversPanel.IsOpen, application.serversPanel.BuildPanel},
		{application.edits.asking, application.edits.build},
	}
}

// build draws the overlays that are open.
func (all overlays) build(context *ui.Context) {
	for _, each := range all {
		if each.open() {
			each.build(context)
		}
	}
}

// anyOpen tells whether an overlay is open.
func (all overlays) anyOpen() bool {
	for _, each := range all {
		if each.open() {
			return true
		}
	}
	return false
}

// ModalOpen tells whether the settings or an overlay cover the window, taking the input.
func (application *Window) ModalOpen() bool {
	return application.settingsScreen.Open || application.overlays.anyOpen()
}

// buildStatusBar says where the development stands, with the facts of this frame.
func (application *Window) buildStatusBar(context *ui.Context) {
	facts := statusbar.Facts{Loading: application.workspace.Reading(), ChangedFiles: len(application.files.changed),
		ChangedProjects: projectsWithChanges(application.workspace.Projects), Projects: len(application.workspace.Projects),
		CommitsOnly: !application.workspace.WorkingTree, ReadOnly: application.settings.ReadOnly}
	facts.Progress = application.progress()
	if application.viewer.IsOpen() {
		project := application.viewer.Project
		if index := application.workspace.ProjectIndex(project.Path); index >= 0 {
			project = application.workspace.Projects[index] // as it is now, read again since it opened
		}
		facts.Branch = statusbar.BranchOf(project)
	}
	application.statusBar.Build(context, application.appearance.Look(), facts, application.serversPanel.BuildButton)
}

// progress is how far the mode on has gone in its work, counted again only when the sidebar's rows
// are made again, as only then can it change.
func (application *Window) progress() statusbar.Progress {
	return application.statusBar.ProgressOf(statusbar.Counted{Listings: application.sidebar.Rebuilds(), Mode: application.mode}, application.powers.countProgress)
}

// countProgress is how far the mode has gone in its work, and its words, for the status bar.
func (powers modePowers) countProgress() statusbar.Progress {
	var counted statusbar.Progress
	if powers.progress != nil {
		counted.Done, counted.Total = powers.progress.Progress()
	}
	if header := powers.header; header != nil && counted.Total > 0 {
		counted.Words = header.Header()
	}
	return counted
}

// buildTitleBar is the top of the viewer's side, and does what its menu was asked.
func (application *Window) buildTitleBar(context *ui.Context) {
	windowWidth, _ := context.Size()
	facts := titlebar.Facts{Width: viewerWidth(windowWidth, application.sidebar.Width, application.sidebarFold.folded), Front: application.front(), Folder: &application.folder,
		ShowsChanges: application.mode.ShowsChanges(), ReadOnly: application.settings.ReadOnly,
		SettingsOpen: application.settingsScreen.Open, HidesStatus: application.sidebar.HidesStatus}
	if facts.Front == titlebar.FileFront {
		facts.File = openFileTitle(&application.viewer, application)
	}
	switch application.titleBar.Build(context, application, facts) {
	case titlebar.ToggleStatus:
		application.sidebar.HidesStatus = !application.sidebar.HidesStatus
	case titlebar.CloseAll:
		application.closeAll()
	}
}

// front is what is in front, for the title bar to name: a folder chosen or the file open, unless
// what the mode shows covers them, else the workspace.
func (application *Window) front() titlebar.Front {
	if cover := application.powers.cover; cover != nil && cover.Covers() {
		return titlebar.WorkspaceFront
	}
	switch {
	case application.folder.Shown:
		return titlebar.FolderFront
	case application.viewer.IsOpen():
		return titlebar.FileFront
	}
	return titlebar.WorkspaceFront
}

// openFileTitle is what the title says of the file open.
func openFileTitle(view *viewer.Viewer, window viewer.Window) title.File {
	return title.File{Reference: view.Reference, Document: view.Document,
		Added: view.Added, Gone: view.Gone, ShowsStatus: view.ShowsStatus(window),
		Unsaved: view.Editing.Unsaved(), SavedAt: view.Editing.SavedAt()}
}

// BuildFileButtons are the buttons of the file open, for the title bar.
func (application *Window) BuildFileButtons(context *ui.Context, compact bool) {
	title.BuildButtons(context, application, &application.viewer, compact, application.mode.ShowsChanges())
}

// FileButtonsWidth is how wide the file's buttons are.
func (application *Window) FileButtonsWidth(context *ui.Context, compact bool) float32 {
	return title.ButtonsWidth(context, &application.viewer, compact, application.mode.ShowsChanges())
}

// BuildMenuItems are the title bar menu's items of the plugins and the review sources on.
func (application *Window) BuildMenuItems(context *ui.Context) {
	application.pluginMenu.BuildItems(context)
}

// buildNotes are the notes of the pointer resting: a hover card, or why a project is left out.
func (application *Window) buildNotes(context *ui.Context) {
	if application.ModalOpen() {
		return
	}
	look := application.appearance.Look()
	notes.BuildHover(context, look, application.navigator.Card())
	if application.sidebarFold.folded {
		return
	}
	if project, found := application.sidebar.PointedLeftOut(context.Pointer()); found {
		notes.BuildLeftOut(context, look, application.serversPanel.LeftOut(project))
	}
}
