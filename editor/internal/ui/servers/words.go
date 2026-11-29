package servers

import (
	"fmt"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
)

// timeLeft says about how long a working server has left, by how long it took the time before:
// "~40 s", "~3 min"; "" when it is ready, was never timed, or already took longer.
func timeLeft(view fleet.View, now time.Time) string {
	if view.Client == nil || view.State == fleet.Ready || view.State == fleet.Broken {
		return ""
	}
	return leftWords(view.Client.LastReading(), now.Sub(view.Progress.Started))
}

// leftWords say about how long is left, by the time before: "~45 s"; "" when untimed or nearly done.
func leftWords(last, elapsed time.Duration) string {
	left := last - elapsed
	switch {
	case last == 0 || left < 5*time.Second:
		return ""
	case left < time.Minute:
		return fmt.Sprintf("~%d s", (int(left.Seconds())+4)/5*5)
	}
	return fmt.Sprintf("~%d min", int((left + 30*time.Second).Minutes()))
}

// lastTime says how long a server took the time before: "last time 1:12"; "" when unknown.
func lastTime(view fleet.View) string {
	if view.Client == nil || view.Client.LastReading() == 0 {
		return ""
	}
	return "last time " + fleet.Clock(view.Client.LastReading())
}

// shortStatus is a working server in a few words, for the status bar: "Java · indexing 45 %".
func (panel *Panel) shortStatus(view fleet.View) string {
	words := panel.languageOf(view.Name) + " · " + strings.ToLower(strings.SplitN(view.Headline, " · ", 2)[0])
	done, total := fleet.ProjectsDone(view.Progress)
	switch {
	case total > 1:
		words += fmt.Sprintf(" %d/%d", done, total)
	case view.Progress.Percent >= 0:
		words += fmt.Sprintf(" %d %%", view.Progress.Percent)
	}
	return words
}

// WaitingWords say what a question waits for, and about how long is left: "Waiting for kotlin-lsp
// · importing (9 of 16) · 0:48 · ~40 s left".
func WaitingWords(client *languageserver.Client, now time.Time) string {
	words := "Waiting for " + fleet.StatusOf(client.Server.Name, client.Progress(), now)
	if left := timeLeft(fleet.RunningView(client), now); left != "" {
		words += " · " + left + " left"
	}
	return words
}
