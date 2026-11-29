package fleet

import (
	"context"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// usage is what a running server takes: memory, its own and its processes', and its index on disk.
type usage struct {
	memory, index int64
	indexKnown    bool
	daemons       int // the daemons of its build tool's own home running
}

const measureEvery = 2 * time.Second

// Measure measures the running servers in the background, at most every measureEvery; call it each
// frame while their usage is shown. An index, slow to measure, is measured once per server.
func (fleet *Fleet) Measure(now time.Time) {
	if fleet.measuring || now.Sub(fleet.measuredAt) < measureEvery {
		return
	}
	fleet.measuring = true
	clients, before := map[string]*languageserver.Client{}, map[string]usage{}
	for key, client := range fleet.running {
		clients[key], before[key] = client, fleet.usage[key]
	}
	fleet.work.Run("measure servers", func(context.Context) func() {
		measured := map[string]usage{}
		for key, client := range clients {
			measured[key] = measure(client, before[key])
		}
		return func() {
			fleet.usage, fleet.measuring, fleet.measuredAt = measured, false, time.Now()
			time.AfterFunc(measureEvery, fleet.wake) // a frame that no longer shows it asks nothing
		}
	})
}

// measure is what a server takes now, its index as measured before when it was.
func measure(client *languageserver.Client, before usage) usage {
	taken := before
	taken.memory = languageserver.MemoryOf(client.Process())
	if home := client.Server.Import.Help.Home; client.Server.Import.OwnHome && home != nil && client.DataFolder() != "" {
		taken.daemons = home.Daemons(client.DataFolder())
	}
	if !taken.indexKnown {
		taken.index, taken.indexKnown = languageserver.IndexesSize(client.DataFolder(), client.Server), true
	}
	return taken
}

// Usage writes what a server takes, by key: "memory 1.2 GB · index 4.1 GB"; "" until it is measured.
func (fleet *Fleet) Usage(key string) string {
	taken, measured := fleet.usage[key]
	if !measured {
		return ""
	}
	text := "memory " + bytesOf(taken.memory)
	if taken.index > 0 {
		text += " · index " + bytesOf(taken.index)
	}
	return text
}

// Daemons is how many Gradle daemons of a server's own Gradle home run, by key, as last measured.
func (fleet *Fleet) Daemons(key string) int { return fleet.usage[key].daemons }
