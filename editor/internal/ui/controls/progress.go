package controls

import (
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// progressHeight is the height of a progress bar laid out on its own, in pixels.
const progressHeight = 4

// progressTrackTint is how far a progress bar's track goes from the hover colour towards the ink:
// enough to show the bar while nothing is done.
const progressTrackTint = 0.12

// ProgressInk is the colour of how much is done, and of its count: quiet, green once all is done.
func ProgressInk(palette ui.Theme, done, total int) draw2d.Color {
	if done == total {
		return palette.Positive
	}
	return palette.InkQuiet
}

// ProgressTrack is the colour of a progress bar's track, behind the part done.
func ProgressTrack(look theme.Look, palette ui.Theme) draw2d.Color {
	return look.Hover.Mix(palette.Ink, progressTrackTint)
}

// PaintProgress paints a bar of how much of total is done across an area, round at its ends: its
// track, then the part done in ink.
func PaintProgress(drawing *draw2d.List, area draw2d.Rectangle, done, total int, ink, track draw2d.Color) {
	radius := area.Height / 2
	drawing.Rectangle(area, radius, track, draw2d.Color{}, 0)
	if done <= 0 || total <= 0 {
		return
	}
	part := area
	part.Width = area.Width * float32(done) / float32(total)
	drawing.Rectangle(part, radius, ink, draw2d.Color{}, 0)
}

// ProgressBar is a progress bar laid out on its own, as any box is. It keeps what it shows this
// frame for its painting, which is made once, so a frame that shows the bar allocates nothing for
// it; keep one for each bar shown at once.
type ProgressBar struct {
	done, total int
	ink, track  draw2d.Color
	painting    func(area draw2d.Rectangle, drawing *draw2d.List)
}

// Build lays out the bar width pixels wide, showing done of total in ProgressInk.
func (bar *ProgressBar) Build(context *ui.Context, look theme.Look, width float32, done, total int) {
	bar.done, bar.total = done, total
	bar.ink, bar.track = ProgressInk(context.Theme, done, total), ProgressTrack(look, context.Theme)
	if bar.painting == nil {
		bar.painting = bar.paint
	}
	context.Paint(ui.Layout{Width: ui.Fixed(width), Height: ui.Fixed(progressHeight)}, bar.painting)
}

// paint draws the bar in its area, as Build left it.
func (bar *ProgressBar) paint(area draw2d.Rectangle, drawing *draw2d.List) {
	PaintProgress(drawing, area, bar.done, bar.total, bar.ink, bar.track)
}
