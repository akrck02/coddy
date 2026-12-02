package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/moderail"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/diff"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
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
			holder.SearchWith(&application.uses)
		}
	}
	application.turnOn(chosen)
	application.commands = loadKeyProfiles(application)
}

// setMode turns a mode on; the file open stays open, shown as the mode shows a file.
func (application *Window) setMode(chosen mode.Mode) {
	if application.mode == chosen {
		return
	}
	application.turnOn(chosen)
	application.sidebar.Stale = true
	application.viewer.SetUses(application.powers.usesOfFile(application.viewer.Reference))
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
		application.sidebarFold.buildButton(context, application.Binding("toggle-sidebar"))
	})
}

// usesHolder is the mode that shows the uses of a name, when the reader has one; otherwise the
// finder lists them.
func (application *Window) usesHolder() (mode.UsesHolder, bool) {
	return application.usesMode, application.usesMode != nil
}

// The window is the Host of usesearch: what follows is what only it can do.

// ShowUses shows the uses found so far: in the uses mode, turning it on when the search starts
// (opening), or in the finder.
func (application *Window) ShowUses(search *usesearch.Search, note string, opening bool) {
	holder, held := application.usesHolder()
	if !held {
		listed := application.uses.Listed(search)
		if opening {
			application.finder.ShowUsesFrom(application, "uses of "+search.Name, search.Home, listed)
		} else {
			application.finder.UpdateUses(application, listed)
		}
		application.finder.Note = note
		return
	}
	holder.SetUses(search.Name, search.Home, application.uses.ModeUses(search), note)
	if opening {
		application.setMode(holder)
	}
	application.markUses()
}

// NoteUses says again how the search of uses goes, its uses unchanged.
func (application *Window) NoteUses(note string) {
	if holder, held := application.usesHolder(); held {
		holder.SetUsesNote(note)
		return
	}
	application.finder.Note = note
}

// markUses gives the viewer the uses of the file open, when the uses mode is on.
func (application *Window) markUses() {
	view := &application.viewer
	if !view.IsOpen() {
		return
	}
	marked := application.powers.usesOfFile(view.Reference)
	view.SetUses(marked)
	if len(marked) > 0 && view.Mode == viewer.FileView && view.Editing.Buffer == nil {
		view.SetMode(viewer.UsesView)
	}
}

// usesOfFile are the uses to mark in a file: those of the uses mode, while it is on.
func (powers modePowers) usesOfFile(file workspace.FileReference) map[int][]diff.Span {
	if holder := powers.uses; holder != nil {
		return holder.UsesIn(file)
	}
	return nil
}

// RevealLine opens a file at a line, marked, and shows it in the sidebar.
func (application *Window) RevealLine(file workspace.FileReference, line int) {
	application.OpenFileAt(file, line)
	application.sidebar.RevealFile(application, file)
}

// Relist lists the files again, as what the mode lists changed.
func (application *Window) Relist() { application.sidebar.Invalidate() }
