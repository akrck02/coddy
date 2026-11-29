package usesearch

import (
	"context"
	"path/filepath"
	"sort"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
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
	found := project.SearchEach(stop, queue.Read, projects, name, options)
	byProject := map[string][]versioncontrol.Hit{}
	for position, project := range projects {
		byProject[project.Path] = found[position]
	}
	return byProject
}

// addCandidates keeps the places holding the name the server did not give, nearest projects first.
func (uses *Uses) addCandidates(search *Search, hits map[string][]versioncontrol.Hit) {
	places := candidatesOf(search, hits)
	projects := uses.workspace.Projects
	nearness, rank := Nearness(projects, search.Home), make(map[string]int, len(projects))
	for index, project := range projects {
		rank[project.Path] = nearness[index]
	}
	sort.SliceStable(places, func(first, second int) bool {
		one, other := places[first], places[second]
		if rank[one.project] != rank[other.project] {
			return rank[one.project] < rank[other.project]
		}
		return one.path < other.path || one.path == other.path && one.at.Line < other.at.Line
	})
	if len(places) > usesCheckLimit {
		search.progress.left, places = len(places)-usesCheckLimit, places[:usesCheckLimit]
	}
	search.pending, search.progress.total = places, len(places)
	holding := map[string]bool{}
	for _, place := range places {
		holding[place.project] = true
	}
	search.progress.projects = len(holding)
	markProbable(search, uses.Mentions)
}

// candidatesOf are the places git found that hold the name as a word and the server did not give.
func candidatesOf(search *Search, hits map[string][]versioncontrol.Hit) []candidate {
	var places []candidate
	for project, found := range hits {
		for _, hit := range found {
			path := filepath.Join(project, filepath.FromSlash(hit.Path))
			for _, column := range navigation.WordColumns(hit.Text, search.Name) {
				at := languageserver.Position{Line: hit.Line - 1, Character: languageserver.UTF16Column(hit.Text, len([]rune(hit.Text[:column])))}
				if _, known := search.found[placeKey(languageserver.Location{URI: languageserver.FileURI(path), Range: languageserver.Range{Start: at}})]; !known {
					places = append(places, candidate{path: path, project: project, at: at})
				}
			}
		}
	}
	return places
}

// Nearness ranks each project, by index, by how near it is to the project at home, for the uses
// of a name found there: home first (0), then the projects with changes (1), then the others (2).
func Nearness(projects []*project.Project, home int) []int {
	ranks := make([]int, len(projects))
	for index, project := range projects {
		switch {
		case index == home:
			ranks[index] = 0
		case len(project.Changes) > 0:
			ranks[index] = 1
		default:
			ranks[index] = 2
		}
	}
	return ranks
}
