package fleet

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/akrck02/coddy/editor/internal/configuration"
	"github.com/akrck02/coddy/editor/internal/format/english"
	"github.com/akrck02/coddy/editor/internal/install"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/datafolder"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// startWait is how long a server gets to start and answer initialize.
const startWait = 2 * time.Minute

// crashLimit is how many times a server may stop on its own before the reader stops starting it.
const crashLimit = 3

// Start starts a server in the background for a project; one that waits for another is queued.
func (fleet *Fleet) Start(server languageserver.Server, root, key, project string) {
	standing, running := fleet.standingOf(server.Name), fleet.at(key)
	running.name, running.root = server.Name, root
	if other := fleet.importingBefore(server); running.stopping || other != "" {
		standing.waitsOn = other // "" while the one before ends: the views show no wait
		fleet.touched()
		return
	}
	standing.waitsOn = ""
	running.starting = true
	fleet.touched()
	folders := fleet.foldersFor(server)
	projects := folders
	if !server.OnePerWindow {
		projects = []string{project}
	}
	launch := languageserver.Launch{Root: root, Folders: folders, DataFolder: dataFolderOf(fleet.data, server), OnChange: fleet.wake}
	fleet.launch(server, key, launch, loadOptionsOf(fleet.models.Workspace, projects))
}

// launch starts a server on the queue, once it has room for its index and its projects are
// snapshotted; options are how each project is read, to snapshot it.
func (fleet *Fleet) launch(server languageserver.Server, key string, launch languageserver.Launch, options map[string]project.LoadOptions) {
	data := launch.DataFolder
	fleet.work.Run("start "+key, func(context.Context) func() {
		removed, _ := datafolder.PruneIndexes(data, server, time.Now()) // an index it cannot remove stays
		if why := roomFor(fleet.FreeSpace, server, data); why != "" {
			return func() { fleet.lacksRoom(server.Name, key, why) }
		}
		snapshots := serverfiles.TakeEach(server.Name, options)
		models, lastReading := fromDataFolder(fleet.help, server, &launch)
		requestContext, cancel := context.WithTimeout(context.Background(), startWait)
		defer cancel()
		client, err := languageserver.Start(requestContext, server, launch)
		return func() {
			if len(removed) > 0 {
				fleet.models.Toast(server.Name + ": removed " + english.Count(len(removed), "old index") + " of projects no longer open")
			}
			running := fleet.at(key)
			running.models, running.modelsAt, running.modelsErr, running.lastReading = models, time.Time{}, "", lastReading
			if fleet.started(server, key, client, err) {
				fleet.written.KeepSnapshots(snapshots) // a server that never ran wrote nothing
			}
		}
	})
}

// lacksRoom leaves a server that lacks disk space for its index unstarted, and says why.
func (fleet *Fleet) lacksRoom(name, key, why string) {
	fleet.at(key).starting = false
	fleet.standingOf(name).failed = why
	fleet.touched()
	fleet.models.Toast(name + " did not start: " + why)
}

// started keeps and watches a server that started, or says why it did not; true when it runs.
func (fleet *Fleet) started(server languageserver.Server, key string, client *languageserver.Client, err error) bool {
	running, standing := fleet.at(key), fleet.standingOf(server.Name)
	running.starting = false
	fleet.touched()
	switch {
	case errors.Is(err, languageserver.ServerNotFound):
		standing.missing, standing.installable = true, install.Runnable(server.Install)
		fleet.models.Toast(server.Name + " is not installed: " + server.Install)
	case err != nil:
		standing.failed = err.Error() // not tried again until the reader starts again
		fleet.models.Toast(server.Name + " did not start: " + err.Error())
	case fleet.stopped:
		go client.Stop()
	default:
		running.client, running.released, running.releasedAt = client, 0, time.Time{}
		fleet.afterImports(key, client, true)
		rememberReading(fleet.work, client)
		fleet.work.WhenDone(client.Done(), func() { fleet.ended(server.Name, key, client) })
		fleet.watchRest()
		return true
	}
	return false
}

// ended forgets a server that stopped on its own; one that keeps stopping is left stopped.
func (fleet *Fleet) ended(name, key string, client *languageserver.Client) {
	running, standing := fleet.at(key), fleet.standingOf(name)
	if fleet.stopped || running.client != client {
		return // the window stopped it
	}
	running.forget()
	fleet.touched()
	standing.crashes++
	if standing.crashes >= crashLimit {
		standing.failed = "it stopped " + strconv.Itoa(crashLimit) + " times"
		fleet.models.Toast(name + " stopped again: it is left stopped until the reader starts again")
		return
	}
	fleet.models.Toast(name + " stopped; it starts again when a file needs it")
}

// fromDataFolder reads, from a server's data folder, what its launch is given: where its index is,
// and the projects read from their kept model in place of an import. It gives how the projects'
// models were chosen, and how long it took to read them last time.
func fromDataFolder(help ImportHelp, server languageserver.Server, launch *languageserver.Launch) (datafolder.Models, time.Duration) {
	data := launch.DataFolder
	if server.Import.OwnHome {
		launch.Home = help.Home
	}
	if data == "" {
		return datafolder.Models{}, 0
	}
	if server.Index.Option != "" {
		indexed := launch.Folders
		if launch.Root != "" {
			indexed = []string{launch.Root}
		}
		launch.IndexFolder = datafolder.IndexFolder(data, server, indexed)
	}
	var models datafolder.Models
	if help.keepsModels(server) && launch.Root == "" {
		models = datafolder.ChooseModels(data, server, help.Builds, launch.Folders)
		launch.StandIns = models.StandIns
	}
	return models, datafolder.LastReading(data)
}

// dataFolderOf is where a server keeps its index: in the folder the settings name, or the reader's own.
func dataFolderOf(data string, server languageserver.Server) string {
	if server.DataFlag == "" {
		return ""
	}
	folder := data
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
	running := fleet.at(key)
	running.stopping = true
	go client.Stop()
	fleet.work.WhenDone(client.Exited(), func() { running.stopping = false })
}

// importingBefore is a server this one waits for that is still starting or importing; "" for none.
func (fleet *Fleet) importingBefore(server languageserver.Server) string {
	for _, each := range fleet.places {
		if each.starting && slices.Contains(server.Import.After, each.name) {
			return each.name
		}
	}
	for _, each := range fleet.places {
		if each.client != nil && slices.Contains(server.Import.After, each.name) && !each.client.Ready() {
			return each.name
		}
	}
	return ""
}

// bytesPerGigabyte turns the gigabytes a server's index needs free into bytes.
const bytesPerGigabyte = 1 << 30

// roomFor says why a server lacks the free disk space it asks for, as freeSpace measures it; "" when it has it.
func roomFor(freeSpace func(folder string) (uint64, error), server languageserver.Server, data string) string {
	needs := server.Index.NeedsFreeGigabytes * bytesPerGigabyte
	if needs == 0 || data == "" {
		return ""
	}
	free, err := freeSpace(data)
	if err != nil || free >= needs {
		return "" // a disk it cannot measure is not kept from it
	}
	return fmt.Sprintf("it needs %s free on the disk of %s, which has %s (its index takes %s): "+
		"free some, or keep its index on another disk with -server-data", bytesOf(int64(needs)), data,
		bytesOf(int64(free)), bytesOf(datafolder.IndexesSize(data, server)))
}

// loadOptionsOf are how the workspace reads each project, worked out on the interface's goroutine for a job.
func loadOptionsOf(workspace *workspace.Workspace, projects []string) map[string]project.LoadOptions {
	options := map[string]project.LoadOptions{}
	for _, path := range projects {
		options[path] = workspace.LoadOptions(path)
	}
	return options
}
