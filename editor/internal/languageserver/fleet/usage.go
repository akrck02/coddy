package fleet

import (
	"context"
	"strconv"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/datafolder"
	"github.com/akrck02/coddy/editor/internal/machine"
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
	for key, each := range fleet.places {
		if each.client != nil {
			clients[key], before[key] = each.client, each.usage
		}
	}
	fleet.work.Run("measure servers", func(context.Context) func() {
		measured := map[string]usage{}
		for key, client := range clients {
			measured[key] = measure(client, before[key])
		}
		return func() {
			for key, each := range fleet.places {
				each.usage, each.measured = measured[key]
			}
			fleet.measuring, fleet.measuredAt = false, time.Now()
			time.AfterFunc(measureEvery, fleet.wake) // a frame that no longer shows it asks nothing
		}
	})
}

// measure is what a server takes now, its index as measured before when it was.
func measure(client *languageserver.Client, before usage) usage {
	taken := before
	taken.memory = machine.MemoryOf(client.Process())
	taken.daemons = client.Daemons()
	if !taken.indexKnown {
		taken.index, taken.indexKnown = datafolder.IndexesSize(client.DataFolder(), client.Server), true
	}
	return taken
}

// Usage writes what a server takes, by key: "memory 1.2 GB · index 4.1 GB"; "" until it is measured.
func (fleet *Fleet) Usage(key string) string {
	taken := fleet.at(key).usage
	if !fleet.at(key).measured {
		return ""
	}
	text := "memory " + bytesOf(taken.memory)
	if taken.index > 0 {
		text += " · index " + bytesOf(taken.index)
	}
	return text
}

// Daemons is how many daemons of a server's own build tool home run, by key, as last measured.
func (fleet *Fleet) Daemons(key string) int { return fleet.at(key).usage.daemons }

// bytesOf writes a size as a person reads it: "4.1 GB", "300 MB".
func bytesOf(size int64) string {
	switch {
	case size >= 1<<30:
		return strconv.FormatFloat(float64(size)/(1<<30), 'f', 1, 64) + " GB"
	case size >= 1<<20:
		return strconv.Itoa(int(size>>20)) + " MB"
	default:
		return strconv.Itoa(int(size>>10)) + " KB"
	}
}
