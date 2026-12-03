package fleet

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
)

// sight is what a server for the whole window reads: the projects in sight with a file of its
// languages, and the open file's project.
type sight struct {
	open string // the open file's project, as the last Serve was told
	// projects are, by server name, the projects in sight with a file it reads, worked out once
	// each time the projects change
	projects map[string][]string
	adding   map[string]bool // projects being added to a server
}

// restartPause is how long the projects in sight must stay the same before a restart, so a few
// clicks of the filter restart a server once.
const restartPause = 2 * time.Second

// followSight keeps a server for the whole window reading the projects in sight, by telling it or
// by restarting it when it does not follow workspace folders.
func (fleet *Fleet) followSight(client *languageserver.Client, server languageserver.Server, key string) {
	wanted := fleet.foldersFor(server)
	if client.FollowsFolders() {
		fleet.tellSight(client, server, wanted)
		return
	}
	running := fleet.at(key)
	if fleet.loading() || client.ReadsExactly(wanted) || slices.Equal(running.restart, wanted) {
		return
	}
	if !client.Ready() {
		return // a restart would throw an import away
	}
	running.restart = wanted
	fleet.restartLater(server, key, client)
}

// restartLater restarts a server once the projects in sight stayed the same for restartPause.
// It is apart from followSight, which runs every frame: the job holding the server would move
// followSight's copy of it to the heap each time.
func (fleet *Fleet) restartLater(server languageserver.Server, key string, client *languageserver.Client) {
	fleet.work.Run("restart "+key, func(stop context.Context) func() {
		if !fleet.work.Synchronous() {
			select {
			case <-time.After(restartPause):
			case <-stop.Done():
				return nil
			}
		}
		return func() { fleet.restart(server, key, client) }
	})
}

// tellSight adds to a server the projects that came into sight, and takes away those that left.
func (fleet *Fleet) tellSight(client *languageserver.Client, server languageserver.Server, wanted []string) {
	if client.ReadsExactly(wanted) {
		return
	}
	for _, project := range wanted {
		if !fleet.sight.adding[project] && !client.HasFolder(project) {
			fleet.addFolder(client, server.Name, project)
		}
	}
	for _, project := range client.Folders() {
		if !slices.Contains(wanted, project) && !fleet.sight.adding[project] {
			fleet.work.Run("", func(context.Context) func() {
				_ = client.RemoveFolder(project) // a server that stopped meanwhile reads nothing
				return nil
			})
		}
	}
}

// addFolder tells a server of one more project, once it is snapshotted.
func (fleet *Fleet) addFolder(client *languageserver.Client, server, project string) {
	fleet.sight.adding[project] = true
	options := loadOptionsOf(fleet.models.Workspace, []string{project})
	fleet.work.Run("add "+project, func(context.Context) func() {
		snapshots := serverfiles.TakeEach(server, options)
		_ = client.AddFolder(project) // a server that stopped meanwhile is told again as it starts
		return func() {
			delete(fleet.sight.adding, project)
			fleet.written.KeepSnapshots(snapshots)
		}
	})
}

// restart stops a server so the next frame starts it for the projects in sight.
func (fleet *Fleet) restart(server languageserver.Server, key string, client *languageserver.Client) {
	running := fleet.at(key)
	running.restart = nil
	wanted := fleet.foldersFor(server)
	if running.client != client || client.ReadsExactly(wanted) {
		return // it stopped meanwhile, or the projects came back to those it reads
	}
	running.forget()
	fleet.touched()
	fleet.models.Toast(server.Name + " starts again to read the " + strconv.Itoa(len(wanted)) + " projects in sight")
	fleet.stop(key, client)
}

// foldersFor are the workspace folders of a server for the whole window: the projects in sight with
// a file of its languages, and the open file's project; nil for a server with roots.
func (fleet *Fleet) foldersFor(server languageserver.Server) []string {
	if !server.OnePerWindow {
		return nil
	}
	folders, worked := fleet.sight.projects[server.Name]
	if !worked {
		for _, project := range fleet.models.Workspace.Projects {
			if (server.ReadsAll || fleet.models.InSight(project)) && hasFileOf(project, server) && fleet.importable(server, project.Path) {
				folders = append(folders, project.Path)
			}
		}
		fleet.sight.projects[server.Name] = folders
	}
	open := fleet.sight.open
	if open != "" && !slices.Contains(folders, open) && fleet.importable(server, open) {
		folders = append(slices.Clip(folders), open)
	}
	return folders
}

// importable tells whether a server can import a project's build; the views list the projects it
// cannot, so they are made again the first time one is asked.
func (fleet *Fleet) importable(server languageserver.Server, project string) bool {
	can, asked := fleet.Imports.importable(server, project)
	if asked {
		fleet.touched()
	}
	return can
}

// hasFileOf tells whether a project has a file a server reads.
func hasFileOf(project *project.Project, server languageserver.Server) bool {
	return slices.ContainsFunc(project.Files, func(path string) bool {
		return slices.Contains(server.Languages, language.ServerLanguageOf(path))
	})
}
