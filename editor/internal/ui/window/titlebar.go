package window

import (
	"fmt"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer/title"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

const (
	// compactBar is the bar's width under which it drops words to keep its buttons
	compactBar = 760
	// toolWidth is a tool button's width, square as tall as a control in Go UI, and the gap after it
	toolWidth = 32
	// barGap is the room between the bar's title and its buttons
	barGap = 8
)

// buildTitleBar is the top of the viewer's side: the file open by its path, or the workspace, then
// the search, the file's buttons, the mode's own buttons and the menu.
func (application *Window) buildTitleBar(context *ui.Context) {
	windowWidth, _ := context.Size()
	barWidth := application.viewerWidth(windowWidth)
	compact := barWidth < compactBar
	file := application.showsFile()
	buttons := toolWidth + application.modeButtonsWidth() + toolWidth // the search and the menu
	if file {
		buttons += application.viewer.ButtonsWidth(context, compact, application.mode.ShowsChanges()) + 13
	}
	room := barWidth - 2*pane.BarPadding - barGap - buttons
	context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(pane.BarHeight), Padding: ui.PadXY(pane.BarPadding, 0), Gap: barGap, AlignY: ui.Center}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 6, AlignY: ui.Center}, func() {
			if application.showsFolder() {
				application.folder.BuildTitle(context)
				return
			}
			if file {
				application.fileTitle.Build(context, application.openFileTitle(), room, compact)
				return
			}
			application.buildWorkspaceTitle(context)
		})
		context.Box(ui.Layout{Gap: 4, AlignY: ui.Center}, func() {
			if file {
				application.viewer.BuildButtons(context, application, compact, application.mode.ShowsChanges())
				context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Fixed(20)}, ui.Look{Fill: context.Theme.Line}, nil)
			}
			controls.ActionButton(context, application.Binding("find-file"), false)
			application.buildModeButtons(context)
			application.buildMenu(context)
		})
	})
}

// showsFile tells whether a file is in front: open, and not covered by a folder or by what the
// mode shows.
func (application *Window) showsFile() bool {
	if !application.viewer.IsOpen() || application.folder.Shown {
		return false
	}
	cover := application.powers.cover
	return cover == nil || !cover.Covers()
}

// showsFolder tells whether a folder is in front: shown, and not covered by what the mode shows.
func (application *Window) showsFolder() bool {
	cover := application.powers.cover
	return application.folder.Shown && (cover == nil || !cover.Covers())
}

// buildWorkspaceTitle names the workspace, and what it is compared against when that was chosen.
func (application *Window) buildWorkspaceTitle(context *ui.Context) {
	context.Text(application.title(), ui.TextStyle{Weight: draw2d.Medium})
	if base := application.workspace.Base; base != "" {
		context.Text("against "+base, ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkQuiet})
	}
}

// buildModeButtons are the settings the mode on uses: in a mode of changes, the changes counted and
// the base; in the others, whether files are edited. The settings themselves are in every mode.
func (application *Window) buildModeButtons(context *ui.Context) {
	if application.mode.ShowsChanges() {
		controls.ActionButton(context, application.Binding("working-tree"), application.workspace.WorkingTree)
		controls.ActionButton(context, application.Binding("choose-base"), false)
	} else {
		readOnly := application.Binding("read-only")
		readOnly.Icon = "lock-open"
		if application.settings.ReadOnly {
			readOnly.Icon = "lock"
		}
		controls.ActionButton(context, readOnly, application.settings.ReadOnly)
	}
	controls.ActionButton(context, application.Binding("show-settings"), application.settingsScreen.Open)
}

// modeButtonsWidth is how wide buildModeButtons is.
func (application *Window) modeButtonsWidth() float32 {
	if application.mode.ShowsChanges() {
		return 3 * toolWidth
	}
	return 2 * toolWidth
}

func (application *Window) title() string {
	switch len(application.workspace.Folders) {
	case 0:
		return "Coddy"
	case 1:
		return workspace.BaseName(application.workspace.Folders[0])
	}
	return fmt.Sprintf("%s and %d more", workspace.BaseName(application.workspace.Folders[0]), len(application.workspace.Folders)-1)
}

// menuName is what the menu's button, an icon alone, is called by a screen reader
const menuName = "More"

// buildMenu is the menu of what is done less often, such as opening a folder or closing.
func (application *Window) buildMenu(context *ui.Context) {
	context.MenuButton("ellipsis", "##"+menuName, func() {
		open := application.Binding("open-folder")
		open.Description = "Open folder…"
		controls.ActionItem(context, open)
		reload := application.Binding("reload")
		reload.Description = "Read the projects again"
		controls.ActionItem(context, reload)
		status, statusIcon := "Hide git status", "eye-off"
		if application.sidebar.HidesStatus {
			status, statusIcon = "Show git status", "eye"
		}
		if context.MenuItem(statusIcon, status, "") {
			application.sidebar.HidesStatus = !application.sidebar.HidesStatus
		}
		application.buildPluginItems(context)
		application.buildReviewItems(context)
		context.Separator()
		if context.MenuItem("x", "Close all projects", "") {
			application.closeAll()
		}
	})
}

// openFileTitle is what the title says of the file open.
func (application *Window) openFileTitle() title.File {
	view := &application.viewer
	return title.File{Reference: view.Reference, Document: view.Document,
		Added: view.Added, Gone: view.Gone, ShowsStatus: view.ShowsStatus(application),
		Unsaved: view.Unsaved(), SavedAt: view.SavedAt()}
}
