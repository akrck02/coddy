// Package titlebar is the bar over the file's place: the file open, a folder chosen or the
// workspace, then the search, the file's buttons, the mode's settings and the menu. It shows the
// Facts the window gives it each frame and tells what was asked of it.
package titlebar

import (
	"fmt"

	"github.com/akrck02/coddy/editor/internal/ui/chosenfolder"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer/title"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

const (
	// compactBar is the bar's width under which it drops words to keep its buttons, in pixels
	compactBar = 760
	// toolWidth is a tool button's width, square as tall as a control in Go UI, and the gap after it, in pixels
	toolWidth = 32
	// barGap is the room between the bar's title and its buttons, in pixels
	barGap = 8
	// fileButtonsGap is the room the divider after the file's buttons takes, in pixels
	fileButtonsGap = 13
	// MenuName is what the menu's button, an icon alone, is called by a screen reader
	MenuName = "More"
)

// Window is what the bar asks of the window it heads: its actions, and what only the window draws
// in it.
type Window interface {
	// BuildFileButtons are the buttons of the file open; FileButtonsWidth is how wide they are.
	BuildFileButtons(context *ui.Context, compact bool)
	FileButtonsWidth(context *ui.Context, compact bool) float32
}

// Front is what the bar names: the workspace, a folder chosen in the sidebar, or the file open.
type Front int

const (
	WorkspaceFront Front = iota
	FolderFront
	FileFront
)

// Facts are what the bar shows in a frame.
type Facts struct {
	Width  float32 // in pixels
	Front  Front
	Folder *chosenfolder.Folder // the folder named, at FolderFront
	File   title.File           // the file named, at FileFront
	// ShowsChanges tells whether the mode on shows changes, which offers the base and the working tree
	ShowsChanges, ReadOnly, SettingsOpen, HidesStatus bool
}

// Asked is what the bar's menu was asked to do, besides its actions.
type Asked int

const (
	NothingAsked Asked = iota
	ToggleStatus       // show or hide git's status
	CloseAll           // close every project
)

// Bar is the title bar, made with New.
type Bar struct {
	models    pane.Models
	fileTitle title.Title
	// Menu gives the menu's items of the plugins and the review sources; nil gives none
	Menu Menu
}

// Menu is what adds items of its own to the bar's menu.
type Menu interface {
	BuildItems(context *ui.Context)
}

// New is the title bar of the models' workspace.
func New(models pane.Models) Bar { return Bar{models: models, fileTitle: title.New(models)} }

// Build draws the bar the facts describe; it tells what its menu was asked.
func (bar *Bar) Build(context *ui.Context, window Window, facts Facts) Asked {
	compact := facts.Width < compactBar
	buttons := toolWidth + modeButtonsWidth(facts) + toolWidth // the search and the menu
	if facts.Front == FileFront {
		buttons += window.FileButtonsWidth(context, compact) + fileButtonsGap
	}
	room := facts.Width - 2*pane.BarPadding - barGap - buttons
	asked := NothingAsked
	context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(pane.BarHeight), Padding: ui.PadXY(pane.BarPadding, 0), Gap: barGap, AlignY: ui.Center}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 6, AlignY: ui.Center}, func() {
			bar.buildTitle(context, facts, room, compact)
		})
		context.Box(ui.Layout{Gap: 4, AlignY: ui.Center}, func() {
			if facts.Front == FileFront {
				window.BuildFileButtons(context, compact)
				context.Frame(ui.Layout{Width: ui.Fixed(1), Height: ui.Fixed(20)}, ui.Look{Fill: context.Theme.Line}, nil)
			}
			controls.ActionButton(context, bar.models.Keyboard.Binding("find-file"), false)
			bar.buildModeButtons(context, window, facts)
			asked = bar.buildMenu(context, window, facts.HidesStatus)
		})
	})
	return asked
}

// buildTitle names what is in front: the folder chosen, the file open, or the workspace.
func (bar *Bar) buildTitle(context *ui.Context, facts Facts, room float32, compact bool) {
	switch facts.Front {
	case FolderFront:
		facts.Folder.BuildTitle(context)
	case FileFront:
		bar.fileTitle.Build(context, facts.File, room, compact)
	default:
		bar.buildWorkspaceTitle(context)
	}
}

// buildWorkspaceTitle names the workspace, and what it is compared against when that was chosen.
func (bar *Bar) buildWorkspaceTitle(context *ui.Context) {
	opened := bar.models.Workspace
	context.Text(Name(opened.Folders), ui.TextStyle{Weight: draw2d.Medium})
	if opened.Base != "" {
		context.Text("against "+opened.Base, ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkQuiet})
	}
}

// buildModeButtons are the settings the mode on uses: in a mode of changes, the changes counted and
// the base; in the others, whether files are edited. The settings themselves are in every mode.
func (bar *Bar) buildModeButtons(context *ui.Context, window Window, facts Facts) {
	if facts.ShowsChanges {
		controls.ActionButton(context, bar.models.Keyboard.Binding("working-tree"), bar.models.Workspace.WorkingTree)
		controls.ActionButton(context, bar.models.Keyboard.Binding("choose-base"), false)
	} else {
		readOnly := bar.models.Keyboard.Binding("read-only")
		readOnly.Icon = "lock-open"
		if facts.ReadOnly {
			readOnly.Icon = "lock"
		}
		controls.ActionButton(context, readOnly, facts.ReadOnly)
	}
	controls.ActionButton(context, bar.models.Keyboard.Binding("show-settings"), facts.SettingsOpen)
}

// modeButtonsWidth is how wide buildModeButtons is.
func modeButtonsWidth(facts Facts) float32 {
	if facts.ShowsChanges {
		return 3 * toolWidth
	}
	return 2 * toolWidth
}

// buildMenu is the menu of what is done less often, such as opening a folder or closing; it tells
// what was asked besides the actions.
func (bar *Bar) buildMenu(context *ui.Context, window Window, hidesStatus bool) Asked {
	asked := NothingAsked
	context.MenuButton("ellipsis", "##"+MenuName, func() {
		open := bar.models.Keyboard.Binding("open-folder")
		open.Description = "Open folder…"
		controls.ActionItem(context, open)
		reload := bar.models.Keyboard.Binding("reload")
		reload.Description = "Read the projects again"
		controls.ActionItem(context, reload)
		status, statusIcon := "Hide git status", "eye-off"
		if hidesStatus {
			status, statusIcon = "Show git status", "eye"
		}
		if context.MenuItem(statusIcon, status, "") {
			asked = ToggleStatus
		}
		if bar.Menu != nil {
			bar.Menu.BuildItems(context)
		}
		context.Separator()
		if context.MenuItem("x", "Close all projects", "") {
			asked = CloseAll
		}
	})
	return asked
}

// Name is the workspace's name from its folders: the first, and how many more.
func Name(folders []string) string {
	switch len(folders) {
	case 0:
		return "Coddy"
	case 1:
		return workspace.BaseName(folders[0])
	}
	return fmt.Sprintf("%s and %d more", workspace.BaseName(folders[0]), len(folders)-1)
}
