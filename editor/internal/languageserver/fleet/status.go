package fleet

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// watchProgress redraws the window when a server's progress changes, and each second until it is ready.
func (fleet *Fleet) watchProgress(client *languageserver.Client) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-client.Changes():
			fleet.wake()
		case <-ticker.C:
			if !client.Ready() {
				fleet.wake()
			}
		case <-client.Done():
			return
		}
	}
}

// Status is what each server is doing, in one line.
func (fleet *Fleet) Status() string {
	var texts []string
	for _, part := range fleet.statusParts() {
		texts = append(texts, part.text)
	}
	return strings.Join(texts, "   ")
}

// statusPart is what the status says of one server.
type statusPart struct{ name, text string }

// statusParts are what the status says of each server, sorted, each once.
func (fleet *Fleet) statusParts() []statusPart {
	var parts []statusPart
	for key := range fleet.starting {
		name := strings.Fields(key)[0]
		parts = append(parts, statusPart{name, name + " · starting"})
	}
	for key, client := range fleet.running {
		name := strings.Fields(key)[0]
		parts = append(parts, statusPart{name, StatusOf(name, client.Progress(), time.Now())})
	}
	for name, other := range fleet.queued {
		if server, found := fleet.Named(name); found && fleet.importingBefore(server) == "" {
			delete(fleet.queued, name) // the other is done: the next frame that needs it starts it
			fleet.touched()
			continue
		}
		parts = append(parts, statusPart{name, name + " waits for " + other + " to import"})
	}
	for _, name := range fleet.resting {
		parts = append(parts, statusPart{name, name + " resting"})
	}
	for name := range fleet.missing {
		parts = append(parts, statusPart{name, name + " not installed"})
	}
	for name := range fleet.failed {
		parts = append(parts, statusPart{name, name + " failed"})
	}
	sort.Slice(parts, func(first, second int) bool { return parts[first].text < parts[second].text })
	return slices.CompactFunc(parts, func(first, second statusPart) bool { return first.text == second.text })
}

// StatusOf says what one server is doing: "jdtls · indexing 45 % · 0:40", or "gopls ready".
func StatusOf(name string, progress languageserver.Progress, now time.Time) string {
	if progress.Phase == "ready" {
		return name + " ready"
	}
	doing := progress.Phase
	if detail := progress.Detail; detail != "" && !strings.HasSuffix(strings.TrimSpace(detail), "%") {
		doing += " " + detail
	}
	if progress.Phase == "importing" && progress.Total > 1 {
		doing += fmt.Sprintf(" (%d of %d)", progress.Done, progress.Total)
	}
	if progress.Percent >= 0 {
		doing += " " + strconv.Itoa(progress.Percent) + " %"
	}
	return name + " · " + doing + " · " + Clock(now.Sub(progress.Started))
}

// Clock writes a time as minutes and seconds: 3:07.
func Clock(length time.Duration) string {
	seconds := int(length.Seconds())
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
