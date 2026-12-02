package finder

import (
	"context"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// searchContent looks for a text in the projects searchable, a few at a time, after a typing pause.
func (finder *Finder) searchContent(window Window, text string) {
	if tooShort(text) {
		finder.models.Work.Cancel(contentSearch)
		finder.Hits, finder.searching, finder.truncated = nil, false, false
		return
	}
	indexes, projects := searchableProjects(finder.models.Projects, finder.models.Workspace.Projects, finder.Project)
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
func searchableProjects(inSight pane.Projects, all []*project.Project, only int) (indexes []int, projects []*project.Project) {
	for index, each := range all {
		if inSight.Searchable(index) && (only < 0 || index == only) {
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

// Use is a place a language server found a name used: the line from 1, the column in bytes from 0,
// and the length in characters.
type Use struct {
	Project      int
	Path         string
	Line, Column int
	Length       int
	Text         string
}

// ShowUses opens the finder on places a language server gave, named by what they are ("uses of
// Keeper"), the development's own files first.
func (finder *Finder) ShowUses(window Window, name string, uses []Use) {
	finder.Show(ReferencesScope)
	finder.Name, finder.Home, finder.Note = name, -1, ""
	finder.setUses(window, uses)
}

// ShowUsesFrom is ShowUses with the uses of one project, the name's own, listed first.
func (finder *Finder) ShowUsesFrom(window Window, name string, home int, uses []Use) {
	finder.ShowUses(window, name, uses)
	finder.Home = home
	finder.setUses(window, uses)
}

// UpdateUses replaces the uses listed, as more are found, keeping what was typed to narrow them.
func (finder *Finder) UpdateUses(window Window, uses []Use) {
	if !finder.Open || finder.Scope != ReferencesScope {
		return
	}
	finder.setUses(window, uses)
	finder.Stale = true
}

// setUses keeps the uses sorted: the home project's first, then the development's, then by place.
func (finder *Finder) setUses(window Window, uses []Use) {
	finder.references = finder.references[:0]
	for _, use := range uses {
		if use.Project < 0 || use.Project >= len(finder.models.Workspace.Projects) {
			continue
		}
		change, changed := finder.models.Workspace.Projects[use.Project].ChangeOf(use.Path)
		hit := versioncontrol.Hit{Path: use.Path, Line: use.Line, Column: use.Column, Text: use.Text}
		finder.references = append(finder.references, newContentHit(finder.models.Workspace.Projects, use.Project, change, changed, hit, use.Length))
	}
	sort.SliceStable(finder.references, func(first, second int) bool {
		one, other := finder.references[first], finder.references[second]
		if (one.project == finder.Home) != (other.project == finder.Home) {
			return one.project == finder.Home
		}
		if one.changed != other.changed {
			return one.changed
		}
		if one.project != other.project {
			return one.project < other.project
		}
		if one.Path != other.Path {
			return one.Path < other.Path
		}
		return one.Line < other.Line
	})
}

// narrowed are the uses whose project, file or line hold the query, ignoring case.
func narrowed(uses []ContentHit, query string, projects []*project.Project) []ContentHit {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return uses
	}
	var kept []ContentHit
	for _, use := range uses {
		where := path.Join(projects[use.project].Name, use.Path)
		if strings.Contains(strings.ToLower(where+" "+use.Text), query) {
			kept = append(kept, use)
		}
	}
	return kept
}
