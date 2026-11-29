package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/moderail"
	"github.com/akrck02/coddy/editor/internal/ui/notes"
	"github.com/akrck02/coddy/editor/internal/ui/titlebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer/title"
	"time"

	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/servers"
	"github.com/akrck02/coddy/editor/internal/ui/statusbar"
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
	application.servers.Serve(application.viewer.ServedFile())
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
		application.settingsScreen.Build(context)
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
		case application.folder.Shown:
			application.folder.Build(context)
		default:
			application.viewer.Build(context, application)
		}
	})
}

// viewerWidth is the width right of the rail and the sidebar: the title bar's.
func (application *Window) viewerWidth(windowWidth float32) float32 {
	width := windowWidth - moderail.Width - 1
	if !application.sidebarFolded {
		width -= application.sidebar.Width + 1
	}
	return max(width, 0)
}

// overlay is a dialog or panel drawn over the window, which takes the input while it is open.
// Adding one means adding it to overlaysOf: the frame draws it and ModalOpen knows of it.
type overlay struct {
	open  func() bool
	build func(context *ui.Context)
}

// overlaysOf lists the window's overlays in the order they are drawn, the last one on top.
func overlaysOf(application *Window) []overlay {
	return []overlay{
		{func() bool { return application.finder.Open }, func(context *ui.Context) { application.finder.Build(context, application) }},
		{func() bool { return application.base.Open }, application.buildBaseDialog},
		{application.pluginMenu.DialogOpen, application.pluginMenu.BuildDialog},
		{application.serversPanel.IsOpen, application.serversPanel.BuildPanel},
		{func() bool { return application.questions.unsaved.Open || application.questions.conflict.Open }, application.buildQuestions},
	}
}

// buildOverlays draws the overlays that are open.
func (application *Window) buildOverlays(context *ui.Context) {
	for _, each := range application.overlays {
		if each.open() {
			each.build(context)
		}
	}
}

// ModalOpen tells whether the settings or an overlay cover the window, taking the input.
func (application *Window) ModalOpen() bool {
	if application.settingsScreen.Open {
		return true
	}
	for _, each := range application.overlays {
		if each.open() {
			return true
		}
	}
	return false
}

// buildStatusBar says where the development stands, with the facts of this frame.
func (application *Window) buildStatusBar(context *ui.Context) {
	facts := statusbar.Facts{Loading: application.workspace.Reading(), ChangedFiles: len(application.changedOrder),
		ChangedProjects: application.projectsWithChanges(), Projects: len(application.workspace.Projects),
		CommitsOnly: !application.workspace.WorkingTree, ReadOnly: application.settings.ReadOnly}
	facts.Progress.Done, facts.Progress.Total, facts.Progress.Words = application.progress()
	if application.viewer.IsOpen() {
		facts.Branch = application.openBranch()
	}
	application.statusBar.Build(context, application.appearance.Look(), facts, application.serversPanel.BuildButton)
}

// openBranch is where the open file's branch stands against its base, as the project is now; none
// for a plain folder.
func (application *Window) openBranch() statusbar.Branch {
	project := application.viewer.Project
	for _, current := range application.workspace.Projects {
		if current.Path == project.Path {
			project = current
		}
	}
	if project.Base == "" || project.IsPlainFolder() {
		return statusbar.Branch{} // a plain folder has no branch
	}
	return statusbar.Branch{Name: project.Branch, Base: project.Base, Ahead: project.Ahead}
}

// progress is how far the mode on has gone in its work, for the status bar, and its words. It is
// counted again only when the sidebar's rows are made again, as only then can it change.
func (application *Window) progress() (done, total int, words string) {
	counted := application.counted.Of(progressKey{application.sidebar.Rebuilds(), application.mode}, func(progressKey) progressCount {
		var counted progressCount
		if application.powers.progress != nil {
			counted.done, counted.total = application.powers.progress.Progress()
		}
		if header := application.powers.header; header != nil && counted.total > 0 {
			counted.words = header.Header()
		}
		return counted
	})
	return counted.done, counted.total, counted.words
}

// progressKey is when the mode's progress was counted: at which rows, in which mode.
type progressKey struct {
	rebuilds int
	mode     mode.Mode
}

// progressCount is the mode's progress as it was counted last.
type progressCount struct {
	done, total int
	words       string
}

// buildTitleBar is the top of the viewer's side, and does what its menu was asked.
func (application *Window) buildTitleBar(context *ui.Context) {
	windowWidth, _ := context.Size()
	facts := titlebar.Facts{Width: application.viewerWidth(windowWidth), Front: application.front(), Folder: &application.folder,
		ShowsChanges: application.mode.ShowsChanges(), ReadOnly: application.settings.ReadOnly,
		SettingsOpen: application.settingsScreen.Open, HidesStatus: application.sidebar.HidesStatus}
	if facts.Front == titlebar.FileFront {
		facts.File = application.openFileTitle()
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
func (application *Window) openFileTitle() title.File {
	view := &application.viewer
	return title.File{Reference: view.Reference, Document: view.Document,
		Added: view.Added, Gone: view.Gone, ShowsStatus: view.ShowsStatus(application),
		Unsaved: view.Unsaved(), SavedAt: view.SavedAt()}
}

// BuildFileButtons are the buttons of the file open, for the title bar.
func (application *Window) BuildFileButtons(context *ui.Context, compact bool) {
	application.viewer.BuildButtons(context, application, compact, application.mode.ShowsChanges())
}

// FileButtonsWidth is how wide the file's buttons are.
func (application *Window) FileButtonsWidth(context *ui.Context, compact bool) float32 {
	return application.viewer.ButtonsWidth(context, compact, application.mode.ShowsChanges())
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
	notes.BuildHover(context, look, application.hover)
	if application.sidebarFolded {
		return
	}
	if project, found := application.sidebar.PointedLeftOut(context.Pointer()); found {
		notes.BuildLeftOut(context, look, application.serversPanel.LeftOut(project))
	}
}
