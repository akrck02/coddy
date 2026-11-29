package controls

import (
	"strings"
	"time"

	ui "github.com/akrck02/go-ui"
)

// Toast is a short note shown at the bottom of a window for a few seconds, longer for a longer
// one; a new note takes the place of the one shown.
type Toast struct {
	said  string // the note to show, taken by the next frame
	shown string
	until time.Time
}

// Say shows a note from the next frame on.
func (toast *Toast) Say(note string) { toast.said = note }

// Text is the last note said, shown or still to show, "" when there is none.
func (toast *Toast) Text() string {
	if toast.said != "" {
		return toast.said
	}
	return toast.shown
}

// Build shows the note while it lasts, and asks for a frame when it is due to go. It tells whether
// a note is shown.
func (toast *Toast) Build(context *ui.Context, now time.Time) bool {
	if toast.said != "" {
		toast.shown, toast.until = toast.said, now.Add(toastTime(toast.said))
		toast.said = ""
	}
	if toast.shown == "" || !now.Before(toast.until) {
		toast.shown = ""
		return false
	}
	context.Toast(toast.shown, false)
	context.RequestFrame(toast.until.Sub(now))
	return true
}

// toastTime is how long a note shows: three seconds, and a little more for each word, up to eight.
func toastTime(note string) time.Duration {
	return min(3*time.Second+time.Duration(len(strings.Fields(note)))*250*time.Millisecond, 8*time.Second)
}
