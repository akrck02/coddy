package fleet

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"time"

	"github.com/akrck02/coddy/editor/internal/configuration"
	"github.com/akrck02/coddy/editor/internal/format"
	"github.com/akrck02/coddy/editor/internal/install"
	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// startWait is how long a server gets to start and answer initialize.
const startWait = 2 * time.Minute

// crashLimit is how many times a server may stop on its own before the reader stops starting it.
const crashLimit = 3

// Start starts a server in the background for a project; one that waits for another is queued.
func (fleet *Fleet) Start(server languageserver.Server, root, key, project string) {
	if other := fleet.importingBefore(server); fleet.stopping[key] || other != "" {
		fleet.queued[server.Name] = other // "" while the one before ends: the status shows no wait
		fleet.touched()
		return
	}
	delete(fleet.queued, server.Name)
	fleet.starting[key] = true
	fleet.touched()
	folders := fleet.foldersFor(server)
	projects := folders
	if !server.OnePerWindow {
		projects = []string{project}
	}
	data := fleet.dataFolder(server)
	options := fleet.optionsOf(projects)
	fleet.work.Run("start "+key, func(context.Context) func() {
		removed, _ := languageserver.PruneIndexes(data, server, time.Now()) // an index it cannot remove stays
		if why := fleet.roomFor(server, data); why != "" {
			return func() {
				delete(fleet.starting, key)
				fleet.failed[server.Name] = why
				fleet.touched()
				fleet.host.Toast(server.Name + " did not start: " + why)
			}
		}
		snapshots := takeSnapshots(server.Name, options)
		requestContext, cancel := context.WithTimeout(context.Background(), startWait)
		defer cancel()
		client, err := languageserver.Start(requestContext, server, root, folders, data)
		return func() {
			if len(removed) > 0 {
				fleet.host.Toast(server.Name + ": removed " + format.Count(len(removed), "old index") + " of projects no longer open")
			}
			if fleet.started(server, key, client, err) {
				fleet.keepSnapshots(snapshots) // a server that never ran wrote nothing
			}
		}
	})
}

// started keeps and watches a server that started, or says why it did not; true when it runs.
func (fleet *Fleet) started(server languageserver.Server, key string, client *languageserver.Client, err error) bool {
	delete(fleet.starting, key)
	fleet.touched()
	switch {
	case errors.Is(err, languageserver.ServerNotFound):
		missing := fleet.missing[server.Name]
		missing.installable = install.Runnable(server.Install)
		fleet.missing[server.Name] = missing
		fleet.host.Toast(server.Name + " is not installed: " + server.Install)
	case err != nil:
		fleet.failed[server.Name] = err.Error() // not tried again until the reader starts again
		fleet.host.Toast(server.Name + " did not start: " + err.Error())
	case fleet.stopped:
		go client.Stop()
	default:
		fleet.running[key] = client
		fleet.work.WhenDone(client.Done(), func() { fleet.ended(server.Name, key, client) })
		go fleet.watchProgress(client)
		fleet.watchRest()
		return true
	}
	return false
}

// ended forgets a server that stopped on its own; one that keeps stopping is left stopped.
func (fleet *Fleet) ended(name, key string, client *languageserver.Client) {
	if fleet.stopped || fleet.running[key] != client {
		return // the window stopped it
	}
	delete(fleet.running, key)
	fleet.touched()
	delete(fleet.told, key)
	fleet.crashes[name]++
	if fleet.crashes[name] >= crashLimit {
		fleet.failed[name] = "it stopped " + strconv.Itoa(crashLimit) + " times"
		fleet.host.Toast(name + " stopped again: it is left stopped until the reader starts again")
		return
	}
	fleet.host.Toast(name + " stopped; it starts again when a file needs it")
}

// dataFolder is where a server keeps its index: the settings' folder, or the reader's own.
func (fleet *Fleet) dataFolder(server languageserver.Server) string {
	if server.DataFlag == "" {
		return ""
	}
	folder := fleet.data
	if folder == "" {
		folder = configuration.Path("servers")
	}
	if folder == "" {
		return ""
	}
	return filepath.Join(folder, server.Name)
}

// stop stops a server in the background, noting it stopping until its process has ended.
func (fleet *Fleet) stop(key string, client *languageserver.Client) {
	fleet.stopping[key] = true
	go client.Stop()
	fleet.work.WhenDone(client.Exited(), func() { delete(fleet.stopping, key) })
}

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
