package window

import (
	"context"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// showToast shows the last note for a few seconds, longer for a longer one, and asks for a frame
// when it is due to go.
func (application *Window) showToast(context *ui.Context, now time.Time) bool {
	if application.toast != "" {
		application.shownToast, application.toastUntil = application.toast, now.Add(toastTime(application.toast))
		application.toast = ""
	}
	if application.shownToast == "" || !now.Before(application.toastUntil) {
		application.shownToast = ""
		return false
	}
	context.Toast(application.shownToast, false)
	context.RequestFrame(application.toastUntil.Sub(now))
	return true
}

// toastTime is how long a note shows: three seconds, and a little more for each word, up to eight.
func toastTime(note string) time.Duration {
	return min(3*time.Second+time.Duration(len(strings.Fields(note)))*250*time.Millisecond, 8*time.Second)
}

// buildNotes are the notes of the pointer resting: a hover card, or why a project is left out.
func (application *Window) buildNotes(context *ui.Context) {
	application.buildHover(context)
	application.buildLeftOutNote(context)
}

// leftOutNoteWidth is the width of the note that says why a project is left out of the fleet.
const leftOutNoteWidth = 320

// buildLeftOutNote says why a project is left out while the pointer rests on its sidebar mark.
func (application *Window) buildLeftOutNote(context *ui.Context) {
	if application.sidebarFolded || application.ModalOpen() {
		return
	}
	x, y := context.Pointer()
	project, found := application.sidebar.PointedLeftOut(x, y)
	if !found {
		return
	}
	palette := context.Theme
	size := palette.SmallTextSize + 1
	measure := func(text string) float32 { return context.Measurer().MeasureText(text, size, draw2d.Regular, 1).Width }
	lines := controls.WrapLines([]string{application.LeftOut(project)}, leftOutNoteWidth-24, measure)
	width, _ := context.Size()
	options := ui.LayerOptions{AlignX: ui.Start, AlignY: ui.Start, Width: ui.Fixed(leftOutNoteWidth),
		Padding: ui.Padding{Left: max(min(x+8, width-leftOutNoteWidth-8), 8), Top: y + 18}}
	look := ui.Look{Fill: palette.Surface, Border: application.appearance.Look().Chosen, BorderWidth: 1, Radius: 8, Shadow: true}
	context.Overlay("left out", options, func() {
		context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.PadXY(12, 10), Gap: 2}, look, func() {
			context.Text("Text only for the Java and Kotlin servers", ui.TextStyle{Size: size, Weight: draw2d.Medium})
			for _, line := range lines {
				context.Text(line, ui.TextStyle{Size: size, Color: palette.InkSoft})
			}
		})
	})
}

// Hover asks the server of the file open about the name the pointer rests on, and drops the card
// once the pointer leaves it. It says nothing when there is no server: resting is not asking.
func (application *Window) Hover(place viewer.Place, resting bool) {
	if !resting {
		application.work.Cancel("hover")
		application.hover = navigation.HoverCard{}
		return
	}
	asked, why := application.runningServer(false)
	if why != "" {
		return
	}
	at := application.positionOf(place)
	application.hover = navigation.HoverCard{Place: place, Resting: true, X: application.pointerX, Y: application.pointerY}
	application.work.Run("hover", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		text, err := asked.Client.Hover(requestContext, asked.Path, at)
		return func() {
			if err == nil && application.hover.Resting && application.hover.Place == place {
				application.hover.Text = text
			}
		}
	})
}

const (
	hoverLineLimit = 14
	hoverWidth     = 520
	// hoverPaddingX and hoverPaddingY are the room around the card's text, in pixels: more above
	// and below than a line's own air, so the first and last lines do not touch the edge
	hoverPaddingX = 12
	hoverPaddingY = 14
	// hoverLineHeight is how tall each line of the card is, its gap included
	hoverLineHeight = 20
)

// buildHover shows the hover card under the pointer, kept inside the window, its long lines
// wrapped to its width.
func (application *Window) buildHover(context *ui.Context) {
	card := application.hover
	if !card.Resting || application.ModalOpen() {
		return
	}
	width, height := context.Size()
	cardWidth := min(hoverWidth, width-16)
	palette := context.Theme
	size := palette.SmallTextSize + 1
	measure := func(text string) float32 { return context.Measurer().MeasureText(text, size, draw2d.Regular, 1).Width }
	lines := limitLines(controls.WrapLines(navigation.HoverLines(card.Text), cardWidth-2*hoverPaddingX, measure))
	if len(lines) == 0 {
		return
	}
	tall := float32(len(lines))*hoverLineHeight + 2*hoverPaddingY
	left := max(min(card.X+8, width-cardWidth-8), 8)
	top := card.Y + 20
	if top+tall > height-8 {
		top = max(card.Y-tall-8, 8)
	}
	options := ui.LayerOptions{AlignX: ui.Start, AlignY: ui.Start, Padding: ui.Padding{Left: left, Top: top}, Width: ui.Fixed(cardWidth)}
	look := ui.Look{Fill: palette.Surface, Border: application.appearance.Look().Chosen, BorderWidth: 1, Radius: 8, Shadow: true}
	context.Overlay("hover", options, func() {
		context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.PadXY(hoverPaddingX, hoverPaddingY), Gap: 2}, look, func() {
			for _, line := range lines {
				context.Text(line, ui.TextStyle{Size: size, Color: palette.Ink})
			}
		})
	})
}

// limitLines keeps a card's first lines, an ellipsis after them when there were more.
func limitLines(lines []string) []string {
	if len(lines) > hoverLineLimit {
		return append(lines[:hoverLineLimit], "…")
	}
	return lines
}
