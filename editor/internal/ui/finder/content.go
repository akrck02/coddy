package finder

import (
	"context"
	"sort"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// searchContent looks for a text in every project shown, a few at a time, after a typing pause.
func (finder *Finder) searchContent(window Window, text string) {
	if tooShort(text) {
		finder.models.Work.Cancel(contentSearch)
		finder.Hits, finder.searching, finder.truncated = nil, false, false
		return
	}
	indexes, projects := searchableProjects(window, finder.models.Workspace.Projects, finder.Project)
	options := versioncontrol.SearchOptions{WorkingTree: finder.models.Workspace.WorkingTree, PerFile: contentPerFile}
	synchronous := finder.models.Work.Synchronous()
	finder.searching = true
	finder.models.Work.Run(contentSearch, func(stop context.Context) func() {
		if !synchronous {
			select {
			case <-time.After(contentPause):
			case <-stop.Done():
				return nil // a newer search, typed during the pause
			}
		}
		found := project.SearchEach(stop, finder.models.Work.Read, projects, text, options)
		return func() { finder.takeHits(window, indexes, found) }
	})
}

// searchableProjects lists the projects the finder may search, and their places in the window:
// every one, or only one when only is not -1.
func searchableProjects(window Window, all []*project.Project, only int) (indexes []int, projects []*project.Project) {
	for index, each := range all {
		if window.Searchable(index) && (only < 0 || index == only) {
			indexes = append(indexes, index)
			projects = append(projects, each)
		}
	}
	return indexes, projects
}

// takeHits lists the hits found, the development's own files first, up to the limit.
func (finder *Finder) takeHits(window Window, indexes []int, found [][]versioncontrol.Hit) {
	finder.Hits, finder.truncated = nil, false
	for position, hits := range found {
		index := indexes[position]
		if index >= len(finder.models.Workspace.Projects) {
			continue
		}
		project := finder.models.Workspace.Projects[index]
		for _, hit := range hits {
			change, changed := project.ChangeOf(hit.Path)
			finder.Hits = append(finder.Hits, newContentHit(finder.models.Workspace.Projects, index, change, changed, hit, 0))
		}
	}
	// the development's own files are what is being reviewed
	sort.SliceStable(finder.Hits, func(first, second int) bool {
		return finder.Hits[first].changed && !finder.Hits[second].changed
	})
	if len(finder.Hits) > contentHitLimit {
		finder.Hits, finder.truncated = finder.Hits[:contentHitLimit], true
	}
	finder.searching = false
	finder.selected = 0
	finder.list.Offset = 0
}
