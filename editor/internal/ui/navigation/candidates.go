package navigation

import (
	"context"
	"path/filepath"
	"sort"
	"sync"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/work"
)

// candidate is a place of another file that holds the name, to check.
type candidate struct {
	path, project string
	at            languageserver.Position
}

// Grep searches every project for a name as a whole word, as many at once as are read together.
func Grep(stop context.Context, queue *work.Queue, projects []*project.Project, name string, options versioncontrol.SearchOptions) map[string][]versioncontrol.Hit {
	found := make([][]versioncontrol.Hit, len(projects))
	var group sync.WaitGroup
	for position, project := range projects {
		group.Add(1)
		go func() {
			defer group.Done()
			queue.Read(stop, func() {
				if project.Control != nil {
					// a project that cannot be searched adds no places to check
					found[position], _ = versioncontrol.Search(stop, project.Control, project.Path, name, options)
				}
			})
		}()
	}
	group.Wait()
	byProject := map[string][]versioncontrol.Hit{}
	for position, project := range projects {
		byProject[project.Path] = found[position]
	}
	return byProject
}

// addCandidates keeps the places holding the name the server did not give, nearest projects first.
func (uses *Uses) addCandidates(search *Search, hits map[string][]versioncontrol.Hit) {
	places := candidatesOf(search, hits)
	rank := projectRanks(uses.host.Projects(), search.Home)
	sort.SliceStable(places, func(first, second int) bool {
		one, other := places[first], places[second]
		if rank[one.project] != rank[other.project] {
			return rank[one.project] < rank[other.project]
		}
		return one.path < other.path || one.path == other.path && one.at.Line < other.at.Line
	})
	if len(places) > usesCheckLimit {
		search.left, places = len(places)-usesCheckLimit, places[:usesCheckLimit]
	}
	search.pending, search.total = places, len(places)
	for _, place := range places {
		search.projects[place.project] = true
	}
	markProbable(search, uses.Mentions)
}

// candidatesOf are the places git found that hold the name as a word and the server did not give.
func candidatesOf(search *Search, hits map[string][]versioncontrol.Hit) []candidate {
	var places []candidate
	for project, found := range hits {
		for _, hit := range found {
			path := filepath.Join(project, filepath.FromSlash(hit.Path))
			for _, column := range wordColumns(hit.Text, search.Name) {
				at := languageserver.Position{Line: hit.Line - 1, Character: languageserver.UTF16Column(hit.Text, len([]rune(hit.Text[:column])))}
				if _, known := search.found[placeKey(languageserver.Location{URI: languageserver.FileURI(path), Range: languageserver.Range{Start: at}})]; !known {
					places = append(places, candidate{path: path, project: project, at: at})
				}
			}
		}
	}
	return places
}

// projectRanks orders the projects for checking: the home one, those with changes, the others.
func projectRanks(projects []*project.Project, home int) map[string]int {
	ranks := map[string]int{}
	for index, project := range projects {
		switch {
		case index == home:
			ranks[project.Path] = 0
		case len(project.Changes) > 0:
			ranks[project.Path] = 1
		default:
			ranks[project.Path] = 2
		}
	}
	return ranks
}
