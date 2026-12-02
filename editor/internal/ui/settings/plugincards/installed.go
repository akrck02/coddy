package plugincards

import (
	"context"
	"errors"
	"time"

	"github.com/akrck02/coddy/editor/internal/install"
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/keyring"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/work"
	platform "github.com/akrck02/go-ui/window"
)

// installWait is how long a program's install may take: go install builds it from its source.
const installWait = 10 * time.Minute

// noKeyringNote is what is said when a secret cannot be saved for want of a keyring: a thing to
// install, not a failure of the person's.
const noKeyringNote = "Secrets are kept only in the system's keyring, and there is none here to keep this one: " +
	"on Linux, install secret-tool (libsecret)."

// Installed are the plugins installed, on or off, and what the section does with them beyond
// drawing: their folder, their badges' pictures, installing what they miss and starting again.
type Installed struct {
	Plugins []*plugins.Plugin
	// Folder is where plugins are installed
	Folder string
	// Pictures keep the pictures of the plugins' badges across frames
	Pictures *theme.Pictures
	// badges are the plugins' badges, made once
	badges map[*plugins.Plugin]badge
	// work runs the installs in the background; say tells a person how something went
	work *work.Queue
	say  func(note string)
	// restartAsked is set by Restart: the program starts again once the window closes
	restartAsked bool
}

// NewInstalled is the plugins installed in folder, installing on queue and telling with say what
// failed; tell is told the badges' pictures that could not be read.
func NewInstalled(installed []*plugins.Plugin, folder string, queue *work.Queue, say func(note string), tell func(error)) Installed {
	return Installed{Plugins: installed, Folder: folder, Pictures: theme.NewPictures(tell), badges: badgesOf(installed), work: queue, say: say}
}

// OpenFolder shows the folder plugins are installed in, in the computer's file manager, making it
// first when no plugin was installed yet.
func (installed *Installed) OpenFolder() {
	if err := plugins.MakeFolder(installed.Folder); err != nil {
		installed.say("The plugins folder could not be made: " + err.Error())
		return
	}
	if !platform.OpenLink(installed.Folder) {
		installed.say("No program here opens " + installed.Folder)
	}
}

// Choose sets one of a plugin's settings and saves it; its program starts again with it at its
// next use. What failed is said too.
func (installed *Installed) Choose(plugin *plugins.Plugin, id string, value any) error {
	err := plugin.Choose(id, value)
	switch {
	case errors.Is(err, keyring.NotAvailable):
		installed.say(noKeyringNote)
	case err != nil:
		installed.say(err.Error())
	}
	return err
}

// restart closes the window, as closing it would, keeping what it keeps, and asks the program to
// start again: plugins turned on or off take part from the start.
func (installed *Installed) restart() {
	installed.restartAsked = true
	platform.Quit()
}

// Stop ends every plugin's program, as the window closes.
func (installed *Installed) Stop() {
	for _, plugin := range installed.Plugins {
		plugin.Stop()
	}
}

// RestartAsked tells whether the window was closed to start again, for the program to do so.
func (installed *Installed) RestartAsked() bool { return installed.restartAsked }

// installMissing installs, in the background and one after another, the programs a plugin misses
// that Coddy can install itself, then looks again for what it misses and says how it went.
func (installed *Installed) installMissing(plugin *plugins.Plugin) {
	if plugin.Installing {
		return
	}
	var runnable []plugins.Missing // a copy: the frame goroutine changes the plugin's own list
	for _, missing := range plugin.Missing {
		if missing.Runnable {
			runnable = append(runnable, missing)
		}
	}
	plugin.Installing = true
	installed.work.Run("install for "+plugin.Name, func(stop context.Context) func() {
		installing, cancel := context.WithTimeout(stop, installWait)
		defer cancel()
		err := installEach(installing, runnable)
		return func() {
			plugin.Installing = false
			plugin.CheckRequirements()
			if err != nil {
				installed.say(err.Error())
				return
			}
			installed.say("Installed what " + plugin.Name + " needs")
		}
	})
}

// installEach runs the install of each program, stopping at the first that fails.
func installEach(stop context.Context, missing []plugins.Missing) error {
	for _, each := range missing {
		if err := install.Run(stop, each.Command, each.Environment); err != nil {
			return err
		}
	}
	return nil
}
