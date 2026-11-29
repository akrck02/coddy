package fleet

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
)

// optionsOf are how each project is read, worked out on the interface's goroutine for a job.
func (fleet *Fleet) optionsOf(projects []string) map[string]project.LoadOptions {
	options := map[string]project.LoadOptions{}
	for _, path := range projects {
		options[path] = fleet.models.Workspace.LoadOptions(path)
	}
	return options
}

// takeSnapshots reads projects afresh and notes what they hold, before a server starts in them.
func takeSnapshots(server string, options map[string]project.LoadOptions) map[string]*serverfiles.Snapshot {
	snapshots := map[string]*serverfiles.Snapshot{}
	for path, asked := range options {
		snapshot := serverfiles.Take(project.Load(context.Background(), path, asked), server)
		snapshots[path] = &snapshot
	}
	return snapshots
}

// keepSnapshots keeps the first snapshot of each project: a later one would take what a server
// wrote already as the person's.
func (fleet *Fleet) keepSnapshots(snapshots map[string]*serverfiles.Snapshot) {
	for path, snapshot := range snapshots {
		if _, taken := fleet.snapshots[path]; !taken {
			fleet.snapshots[path] = snapshot
		}
	}
}
