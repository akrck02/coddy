package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/moderail"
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

// buildModeRail is the strip on the far left that chooses the mode, one key each. The settings
// are no mode: while they show, none is marked, and choosing one leaves them.
func (application *Window) buildModeRail(context *ui.Context) {
	chosen := application.mode
	if application.settingsScreen.Open {
		chosen = nil
	}
	context.Box(moderail.Layout, func() {
		if clicked, found := moderail.BuildButtons(context, application.appearance.Look(), application.modes, chosen); found {
			application.settingsScreen.Open = false
			application.setMode(clicked)
		}
		context.Spacer()
		application.buildFoldButton(context)
	})
}
