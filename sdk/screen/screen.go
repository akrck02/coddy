// Package screen draws a plugin's mode with go-ui: the plugin writes only its build function. It
// is apart from sdk so a plugin with no screen does not depend on go-ui.
package screen

import (
	"encoding/json"

	"github.com/akrck02/coddy/sdk"
	"github.com/akrck02/go-renderer/draw2d"
	"github.com/akrck02/go-renderer/opengl/overlay"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/remote"
)

// FrameMethod is sdk.ModeFrameMethod with its params and result.
const FrameMethod sdk.Request[Params, Result] = sdk.ModeFrameMethod

// Params are mode/frame's params.
type Params struct {
	Width  float32  `json:"width"`
	Height float32  `json:"height"`
	Theme  ui.Theme `json:"theme"`
	// Input is what the pointer did over the screen, from its top left corner. Coddy sends no keys
	// nor typed text yet, so Pressed and Text are always empty.
	Input   remote.Input `json:"input"`
	Folders []string     `json:"folders"`
}

// Result is mode/frame's result: the frame, and a place to open if the person chose one.
type Result struct {
	Frame remote.Frame `json:"frame"`
	Open  *Place       `json:"open,omitempty"`
}

// Place is a line of a file, from 1, for Coddy to open.
type Place struct {
	Path string `json:"path"`
	Line int    `json:"line"`
}

// Screen is a plugin's mode drawn with go-ui: Coddy asks it for frames with mode/frame, and it
// answers with what its build function drew. It is made with New.
type Screen struct {
	surface *remote.Surface
	// answer decodes mode/frame's params for Frame, made once so a frame makes no closure
	answer sdk.Answer
	asked  Params
	open   *Place
}

// New is a screen that draws build, measuring text in the fonts Coddy draws in, so its lines fit.
func New(build func(context *ui.Context, screen *Screen)) (*Screen, error) {
	measurer, err := overlay.NewMeasurer(overlay.Fonts{})
	if err != nil {
		return nil, err
	}
	return NewWithMeasurer(build, measurer), nil
}

// NewWithMeasurer is New with a measurer of your choice: a fake one lets tests need no fonts.
func NewWithMeasurer(build func(context *ui.Context, screen *Screen), measurer draw2d.Measurer) *Screen {
	screen := &Screen{}
	screen.surface = remote.NewSurface(func(context *ui.Context) { build(context, screen) }, measurer)
	screen.answer = sdk.On(FrameMethod, func(params Params) (Result, error) { return screen.Frame(params), nil })
	return screen
}

// Folders are the folders of the projects open in Coddy.
func (screen *Screen) Folders() []string { return screen.asked.Folders }

// Open asks Coddy to open a line of a file, from 1, once this frame is drawn.
func (screen *Screen) Open(path string, line int) { screen.open = &Place{Path: path, Line: line} }

// Frame draws the screen at the size, theme and input Coddy gave, with the place to open the
// build function chose, if any.
func (screen *Screen) Frame(params Params) Result {
	screen.asked, screen.open = params, nil
	frame := screen.surface.Draw(params.Width, params.Height, params.Theme, params.Input)
	return Result{Frame: frame, Open: screen.open}
}

// Answer answers mode/frame: give it to sdk.Handlers.DrawMode.
func (screen *Screen) Answer(params json.RawMessage) (any, error) { return screen.answer(params) }
