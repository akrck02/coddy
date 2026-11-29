package viewer

import (
	"math"

	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// The code's size: 13 pixels to start with, and how far a zoom may take it.
const (
	defaultCodeSize float32 = 13
	smallestCode    float32 = 8
	largestCode     float32 = 32
)

// codeFont is the code's monospaced font: the size it is painted at, and what one character
// measures at that size, measured again only when the size changes.
type codeFont struct {
	size      float32
	measured  float32 // the size charWidth, ascent and descent were measured at
	charWidth float32 // every column's width
	ascent    float32
	descent   float32
	zoomWheel float32 // the wheel turned with Command, not yet a step of zoom
}

// measure measures a character of the code when its size changed.
func (font *codeFont) measure(context *ui.Context) {
	if font.measured == font.size && font.charWidth > 0 {
		return
	}
	font.measured = font.size
	metrics := context.Measurer().MeasureText("M", font.size, draw2d.Mono, 1)
	font.charWidth, font.ascent, font.descent = metrics.Width, metrics.Ascent, metrics.Descent
}

// Zoom makes the code a pixel larger (step 1) or smaller (−1), or brings it back to its first size
// (0); the line at the top stays at the top.
func (view *Viewer) Zoom(step int) {
	size := defaultCodeSize
	if step != 0 {
		size = min(max(view.font.size+float32(step), smallestCode), largestCode)
	}
	if size == view.font.size {
		return
	}
	previous := view.List.RowHeight
	view.font.size = size
	// lines keep the room the first size has: 22 pixels for 13
	view.List.RowHeight = float32(math.Round(float64(size * codeRowHeight / defaultCodeSize)))
	view.List.Offset *= view.List.RowHeight / previous
	view.List.OffsetX *= view.List.RowHeight / previous
}

// CodeSize is the size the code is painted at, in pixels.
func (view *Viewer) CodeSize() float32 { return view.font.size }

// followZoom zooms a step per wheel notch while Command is held; a trackpad's movements add up.
func (view *Viewer) followZoom(context *ui.Context, keys pane.Keys) {
	x, y := context.Pointer()
	if !keys.Command() || !view.List.Area.Contains(x, y) {
		view.font.zoomWheel = 0
		return
	}
	_, vertical := keys.Wheel()
	view.font.zoomWheel += vertical
	for view.font.zoomWheel >= 1 {
		view.font.zoomWheel--
		view.Zoom(1)
	}
	for view.font.zoomWheel <= -1 {
		view.font.zoomWheel++
		view.Zoom(-1)
	}
}
