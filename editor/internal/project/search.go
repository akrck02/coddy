package project

import (
	"context"
	"sync"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// SearchEach searches projects at once, each inside read (a work.Queue's Read, which keeps how
// many read together), and gives each project's hits in the projects' order. A project that
// cannot be searched has none.
func SearchEach(stop context.Context, read func(stop context.Context, reading func()) bool, projects []*Project, text string, options versioncontrol.SearchOptions) [][]versioncontrol.Hit {
	found := make([][]versioncontrol.Hit, len(projects))
	var group sync.WaitGroup
	for position, project := range projects {
		group.Add(1)
		go func() {
			defer group.Done()
			read(stop, func() {
				if project.Control != nil {
					found[position], _ = versioncontrol.Search(stop, project.Control, project.Path, text, options) // a project that cannot be searched has no hits
				}
			})
		}()
	}
	group.Wait()
	return found
}
