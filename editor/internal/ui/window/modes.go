package window

import (
	"fmt"
	"github.com/akrck02/coddy/editor/internal/ui/action"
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
		each.Start(application)
		if strings.EqualFold(each.Name(), name) {
			chosen = each
		}
		if holder, holds := each.(mode.UsesHolder); holds && application.usesMode == nil {
			application.usesMode = holder
		}
	}
	application.turnOn(chosen)
	application.loadKeyProfiles()
	application.buildCommandTable()
}

// setMode turns a mode on. The file open stays open, shown as the mode shows a file: on its
// changes or whole.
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

// modePowers are what the mode that is on can do besides what every mode does, each nil when it
// cannot: found once, when the mode is turned on, not at each call or frame.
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
	application.sidebar.SetListing(chosen)
	application.powers = modePowers{}
	application.powers.button, _ = chosen.(mode.WithFileButton)
	application.powers.progress, _ = chosen.(mode.WithProgress)
	application.powers.header, _ = chosen.(sidebar.Headed)
	application.powers.page, _ = chosen.(mode.WithPage)
	application.powers.cover, _ = chosen.(mode.Cover)
	application.powers.uses, _ = chosen.(mode.UsesHolder)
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

// modeCommands are the keys that turn the modes on: ⌘1 to ⌘9, the first nine, and ⌘⇧0 the next.
func (application *Window) modeCommands() []command {
	var result []command
	for index, each := range application.modes {
		if index >= 9 {
			break // the number keys run out; the rail and ⌘⇧0 still reach the rest
		}
		chosen := each
		result = append(result, command{topic: topicModes, Action: action.Action{
			ID:          "mode-" + modeID(chosen),
			Icon:        chosen.Icon(),
			Description: chosen.Name() + " mode",
			Keys:        keys(fmt.Sprint("Command+", index+1)),
			Do:          func(*ui.Context) { application.setMode(chosen) },
		}})
	}
	return append(result, command{topic: topicModes, Action: action.Action{
		ID:          "next-mode",
		Icon:        "repeat",
		Description: "The next mode",
		Keys:        keys("Command+Shift+0"),
		Do:          func(*ui.Context) { application.nextMode() },
	}})
}

// modesOwnCommands are the keys the modes declare, each kept to while its mode is on, its ID
// named after the mode's so two modes may use the same.
func (application *Window) modesOwnCommands() []command {
	var result []command
	for _, each := range application.modes {
		owner := each
		keyed, hasKeys := each.(mode.WithActions)
		if !hasKeys {
			continue // checked once: the actions are listed when the modes start
		}
		for _, action := range keyed.Actions() {
			own := action.Applies
			action.ID = modeID(owner) + "-" + action.ID
			if action.Icon == "" {
				action.Icon = owner.Icon()
			}
			action.Applies = func() bool { return application.mode == owner && (own == nil || own()) }
			result = append(result, command{Action: action, topic: topicModes, owner: owner.Name()})
		}
	}
	return result
}

// modeID is a mode's name as an id of its commands: "Review" is "review", "Uses of" is "uses-of".
func modeID(each mode.Mode) string {
	return strings.ToLower(strings.Join(strings.Fields(each.Name()), "-"))
}

// OwnAction is an action the mode on declared, with the keys of the profile chosen.
func (application *Window) OwnAction(id string) action.Action {
	return application.Action(modeID(application.mode) + "-" + id)
}

// ownCommands are the keys of the mode on that are kept to it.
func (application *Window) ownCommands() []command {
	var own []command
	for _, each := range application.modesOwnCommands() {
		if each.owner == application.mode.Name() {
			own = append(own, each)
		}
	}
	return own
}

// allCommands are every action of the keys, in the order they are tried: made once the modes
// start, and again when a profile or a key changes, so reading the keys each frame builds nothing.
func (application *Window) allCommands() []command { return application.commandTable }

// progress is how far the mode on has gone in its work, for the status bar, with the words the
// mode says it in; a mode with no work to count shows none. It is counted again only when the
// sidebar's rows are made again, as what it counts changes only then.
func (application *Window) progress() (done, total int, words string) {
	counted := &application.counted
	rebuilds := application.sidebar.Rebuilds()
	if counted.rebuilds != rebuilds || counted.mode != application.mode || !counted.made {
		counted.done, counted.total, counted.words = 0, 0, ""
		if application.powers.progress != nil {
			counted.done, counted.total = application.powers.progress.Progress()
		}
		if header := application.powers.header; header != nil && counted.total > 0 {
			counted.words = header.Header()
		}
		counted.rebuilds, counted.mode, counted.made = rebuilds, application.mode, true
	}
	return counted.done, counted.total, counted.words
}

// progressCount is the mode's progress as it was counted last, and when.
type progressCount struct {
	made        bool
	rebuilds    int
	mode        mode.Mode
	done, total int
	words       string
}
