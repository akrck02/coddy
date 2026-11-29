package viewer

import (
	"time"

	ui "github.com/akrck02/go-ui"
)

// hoverPause is how long the pointer rests on a name before its type and documentation are asked.
const hoverPause = 500 * time.Millisecond

// resting is the pointer resting on the code: since when, and whether the window was asked.
type resting struct {
	place Place
	since time.Time
	on    bool
	asked bool
}

// hoverAt asks the window about the name under a resting pointer, and tells it when it leaves.
func (view *Viewer) hoverAt(context *ui.Context, window Window, x, y float32) {
	navigator, navigates := window.(Navigator)
	if !navigates {
		return
	}
	place, found := view.PlaceAt(x, y)
	found = found && view.List.Area.Contains(x, y) && !window.Keys().Holding()
	rest := &view.rest
	if !found || !rest.on || place != rest.place {
		if rest.asked {
			navigator.Hover(rest.place, false)
		}
		*rest = resting{place: place, since: time.Now(), on: found}
	}
	if !rest.on || rest.asked {
		return
	}
	if waited := time.Since(rest.since); waited < view.HoverPause {
		context.RequestFrame(view.HoverPause - waited) // a window that draws on demand wakes to ask
		return
	}
	rest.asked = true
	navigator.Hover(place, true)
}
