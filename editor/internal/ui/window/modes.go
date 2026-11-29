package window

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
)

// startModes gives each mode its window and turns on the one named, or the first.
func (application *Window) startModes(modes []mode.Mode, name string) {
	application.modes = modes
	chosen := modes[0]
	for _, each := range modes {
		each.Start(application, application.models)
		if strings.EqualFold(each.Name(), name) {
			chosen = each
		}
		if holder, holds := each.(mode.UsesHolder); holds && application.usesMode == nil {
			application.usesMode = holder
		}
	}
	application.turnOn(chosen)
	application.loadKeyProfiles()
}

// setMode turns a mode on; the file open stays open, shown as the mode shows a file.
func (application *Window) setMode(chosen mode.Mode) {
	if application.mode == chosen {
		return
	}
	application.turnOn(chosen)
	application.sidebar.Stale = true
	application.viewer.SetUses(application.usesOfFile(application.viewer.Reference))
	switch {
	case len(application.viewer.Uses) > 0:
		application.viewer.SetMode(viewer.UsesView)
	case chosen.ShowsChanges():
		application.viewer.SetMode(viewer.DiffView)
	default:
		application.viewer.SetMode(viewer.FileView)
	}
	if application.viewer.IsOpen() {
		application.sidebar.RevealFile(application, application.viewer.Reference)
	}
}

// modePowers are what the mode on can do beyond every mode, nil when it cannot: found once it is on.
type modePowers struct {
	button   mode.WithFileButton
	progress mode.WithProgress
	header   sidebar.Headed
	page     mode.WithPage
	cover    mode.Cover
	uses     mode.UsesHolder
}

// turnOn makes a mode the one on, for the window and its sidebar, and finds what it can do.
func (application *Window) turnOn(chosen mode.Mode) {
	application.mode = chosen
	application.ownPrefix = modeID(chosen) + "-"
	application.sidebar.SetListing(chosen)
	application.powers = modePowers{}
	application.powers.button, _ = chosen.(mode.WithFileButton)
	application.powers.progress, _ = chosen.(mode.WithProgress)
	application.powers.header, _ = chosen.(sidebar.Headed)
	application.powers.page, _ = chosen.(mode.WithPage)
	application.powers.cover, _ = chosen.(mode.Cover)
	application.powers.uses, _ = chosen.(mode.UsesHolder)
	application.viewer.Page = nil
	if page := application.powers.page; page != nil {
		application.viewer.Page = page.BuildInsteadOfAFile
	}
}

// nextMode turns on the next mode on the rail, going round.
func (application *Window) nextMode() {
	for index, each := range application.modes {
		if each == application.mode {
			application.setMode(application.modes[(index+1)%len(application.modes)])
			return
		}
	}
}

// modeRailWidth is the mode rail's width.
const modeRailWidth = 48

// buildModeRail is the strip on the far left that chooses the mode, one key each. The settings
// are no mode: while they show, none is marked, and choosing one leaves them.
func (application *Window) buildModeRail(context *ui.Context) {
	palette := context.Theme
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Fixed(modeRailWidth), Height: ui.Grow(), Padding: ui.PadXY(0, 10), Gap: 6, AlignX: ui.Center}, func() {
		for _, place := range application.modes {
			chosen := application.mode == place && !application.settingsScreen.Open
			ink, normal := palette.InkQuiet, ui.Look{Radius: 8}
			if chosen {
				ink, normal = palette.Ink, ui.Look{Fill: application.appearance.Look().Chosen, Radius: 8}
			}
			hovered := normal
			if !chosen {
				hovered.Fill = application.appearance.Look().Hover
			}
			layout := ui.Layout{Width: ui.Fixed(36), Height: ui.Fixed(36), AlignX: ui.Center, AlignY: ui.Center}
			if context.Clickable(place.Description(), layout, ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}, func() {
				context.IconSized(place.Icon(), 20, ink)
			}) {
				application.settingsScreen.Open = false
				application.setMode(place)
			}
			context.Tooltip(place.Description())
		}
		context.Spacer()
		application.buildFoldButton(context)
	})
}
