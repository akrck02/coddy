// Package chosenfolder is a folder chosen in the sidebar, shown in the file's place as a hint of
// what to do, under a title of crumbs down to it.
package chosenfolder

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// iconSize is the size of the search icon over a chosen folder's hint, in pixels
const iconSize float32 = 40

// Hint is the line under the search icon: the title names the folder already
const Hint = "Choose a file, or find one with ⇧⇧"

// Folder is a folder chosen in the sidebar, shown in the file's place as a hint of what to do.
type Folder struct {
	Shown   bool
	Project int    // the folder's project, its place in the window's projects
	Path    string // the folder's path in its project, "" for its top
	// crumbs are the names of the title: the project, then each folder down to this one
	crumbs []string
}

// Show chooses a folder of a project, with the name of its project.
func (folder *Folder) Show(project int, projectName, folderPath string) {
	folder.Shown, folder.Project, folder.Path = true, project, folderPath
	folder.crumbs = append(folder.crumbs[:0], projectName)
	if folderPath != "" {
		folder.crumbs = append(folder.crumbs, strings.Split(folderPath, "/")...)
	}
}

// Build is the hint: a search icon over a line that says what to do, in the middle of the place.
func (folder *Folder) Build(context *ui.Context) {
	palette := context.Theme
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), AlignX: ui.Center, AlignY: ui.Center, Gap: 14}, func() {
		context.IconSized("search", iconSize, palette.InkQuiet.WithAlpha(0.5))
		context.Text(Hint, ui.TextStyle{Color: palette.InkSoft})
	})
}

// BuildTitle names the folder as a breadcrumb that only informs, cut at its end when too long.
func (folder *Folder) BuildTitle(context *ui.Context) {
	context.Frame(ui.Layout{Width: ui.Grow(), Gap: 6, AlignY: ui.Center}, ui.Look{Clip: true}, func() {
		last := len(folder.crumbs) - 1
		for index, name := range folder.crumbs {
			if index == last {
				context.Text(name, ui.TextStyle{Weight: draw2d.Medium})
				return
			}
			controls.CrumbText(context, name)
			controls.CrumbChevron(context)
		}
	})
}

// Crumbs are the names of the title: the project, then each folder down to this one.
func (folder *Folder) Crumbs() []string { return folder.crumbs }
