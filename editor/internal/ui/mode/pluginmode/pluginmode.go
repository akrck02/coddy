// Package pluginmode is a mode a plugin adds: its screen, drawn by the plugin, takes the viewer's
// place. A frame is asked for only on pointer input or when the plugin asks for another, so a
// still screen costs the plugin nothing and a slow plugin shows its last picture.
package pluginmode

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/coddy/sdk/screen"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/remote"
)

// defaultIcon is the rail's icon of a mode whose plugin names none.
const defaultIcon = "puzzle"

// TODO(akrck02): the keys and the typed text could reach the screen too, once a plugin needs a
// field; they are Coddy's shortcuts now. The screen has no accessibility tree yet either.

// Mode is a plugin's mode.
type Mode struct {
	plugin *plugins.Plugin
	window mode.Window
	models pane.Models
	// frame is the last frame the plugin drew, shown until it draws another
	frame remote.Frame
	// area is where the screen was painted last, in window pixels
	area draw2d.Rectangle
	// sentWidth and sentHeight are the size the last frame was asked for
	sentWidth, sentHeight float32
	inputs                inputs
	// asking tells whether a frame is being asked for now
	asking bool
}

// New is the mode of a plugin that contributes one.
func New(plugin *plugins.Plugin) *Mode { return &Mode{plugin: plugin} }

// Name is the mode's name, as the plugin gives it.
func (pluginMode *Mode) Name() string { return pluginMode.plugin.Contributes.Mode.Name }

// Icon is the plugin's icon for its mode, or a puzzle piece.
func (pluginMode *Mode) Icon() string {
	if icon := pluginMode.plugin.Contributes.Mode.Icon; icon != "" {
		return icon
	}
	return defaultIcon
}

// Description is the rail's tooltip: the mode's name and its plugin.
func (pluginMode *Mode) Description() string {
	return pluginMode.Name() + ": a mode of the " + pluginMode.plugin.Name + " plugin"
}

// Start gives the mode its window and models.
func (pluginMode *Mode) Start(window mode.Window, models pane.Models) {
	pluginMode.window, pluginMode.models = window, models
}

// ShowsChanges is false: the plugin's screen shows no file.
func (pluginMode *Mode) ShowsChanges() bool { return false }

// ChangesOnly is false: the sidebar lists every file.
func (pluginMode *Mode) ChangesOnly() bool { return false }

// Decorate adds nothing to the sidebar's rows: the mode's own things are on its screen.
func (pluginMode *Mode) Decorate(sidebar.Row) sidebar.Decoration { return sidebar.Decoration{} }

// Covers is always true: the plugin's screen takes the viewer's place while the mode is on.
func (pluginMode *Mode) Covers() bool { return true }

// BuildOverViewer paints the plugin's last frame where the viewer is, and asks for a new one when
// the pointer acted on it, its size changed, or the plugin asked for another.
func (pluginMode *Mode) BuildOverViewer(context *ui.Context) bool {
	pluginMode.noteInput(context)
	if pluginMode.area.Width != pluginMode.sentWidth || pluginMode.area.Height != pluginMode.sentHeight {
		pluginMode.inputs.add(pluginMode.inputs.last, true)
	}
	pluginMode.askNext()
	if pluginMode.area.Width == 0 {
		context.RequestFrame(0) // the first frame lays the screen out; the next one asks for it
	}
	context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func(area draw2d.Rectangle, drawing *draw2d.List) {
		pluginMode.area = area
		remote.Show(pluginMode.frame, area, drawing)
	})
	return true
}

// noteInput keeps what the pointer did over the screen since the last frame, if anything.
func (pluginMode *Mode) noteInput(context *ui.Context) {
	x, y := context.Pointer()
	area := pluginMode.area
	inside := x >= area.X && y >= area.Y && x < area.X+area.Width && y < area.Y+area.Height
	given := remote.Input{PointerX: x - area.X, PointerY: y - area.Y, PointerDown: context.Pressing() && (inside || pluginMode.inputs.last.PointerDown)}
	if inside {
		_, given.Wheel = pluginMode.models.Keys.Wheel()
	}
	wasInside := pluginMode.inputs.last.PointerX >= 0 && pluginMode.inputs.last.PointerY >= 0 && pluginMode.inputs.last.PointerX < area.Width && pluginMode.inputs.last.PointerY < area.Height
	moved := given.PointerX != pluginMode.inputs.last.PointerX || given.PointerY != pluginMode.inputs.last.PointerY
	if !inside && !wasInside && given.PointerDown == pluginMode.inputs.last.PointerDown {
		return // the pointer is elsewhere, and was
	}
	if moved || given.Wheel != 0 || given.PointerDown != pluginMode.inputs.last.PointerDown {
		pluginMode.inputs.add(given, given.PointerDown != pluginMode.inputs.last.PointerDown)
	}
}

// askNext asks the plugin, in the background, for the frame of the next input waiting.
func (pluginMode *Mode) askNext() {
	if pluginMode.asking || pluginMode.area.Width == 0 {
		return
	}
	input, found := pluginMode.inputs.next()
	if !found {
		return
	}
	params := screen.Params{
		Width: pluginMode.area.Width, Height: pluginMode.area.Height,
		Theme: pluginMode.models.Appearance.Look().Theme, Input: input, Folders: pluginMode.folders(),
	}
	pluginMode.asking, pluginMode.sentWidth, pluginMode.sentHeight = true, params.Width, params.Height
	plugin := pluginMode.plugin
	pluginMode.models.Work.Run("plugin mode "+plugin.Name, func(stop context.Context) func() {
		result, err := plugins.Ask(stop, plugin, screen.FrameMethod, params)
		return func() { pluginMode.take(result, err) }
	})
}

// take shows a frame the plugin drew, opens the place it chose, and asks again if it wants.
func (pluginMode *Mode) take(result screen.Result, err error) {
	pluginMode.asking = false
	pluginMode.plugin.KeepOutcome(err)
	if err != nil {
		pluginMode.models.Toast.Say(err.Error())
		return // the last frame stays
	}
	pluginMode.frame = result.Frame
	if result.Open != nil {
		pluginMode.open(*result.Open)
	}
	if result.Frame.Again {
		pluginMode.inputs.add(remote.Input{PointerX: pluginMode.inputs.last.PointerX, PointerY: pluginMode.inputs.last.PointerY, PointerDown: pluginMode.inputs.last.PointerDown}, false)
	}
}

func (pluginMode *Mode) folders() []string {
	var folders []string
	for _, project := range pluginMode.models.Workspace.Projects {
		folders = append(folders, project.Path)
	}
	return folders
}

// open opens a place the plugin chose, if it is in a project open.
func (pluginMode *Mode) open(place screen.Place) {
	reference, found := workspace.ReferenceOf(pluginMode.models.Workspace.Projects, place.Path)
	if !found {
		pluginMode.models.Toast.Say(place.Path + " is in no project open")
		return
	}
	pluginMode.window.RevealLine(reference, place.Line)
}
