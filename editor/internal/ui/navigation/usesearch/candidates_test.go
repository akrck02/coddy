package usesearch

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// The uses nearest the name are checked and listed first: its own project, then those being changed.
func TestTheHomeProjectComesFirstThenThoseWithChanges(test *testing.T) {
	projects := []*project.Project{
		{Name: "harbour"},
		{Name: "lighthouse", Changes: []versioncontrol.Change{{Path: "lamp.go"}}},
		{Name: "quay"},
	}
	if ranks := Nearness(projects, 2); !slices.Equal(ranks, []int{2, 1, 0}) {
		test.Errorf("from quay the projects rank %v, want 2 1 0", ranks)
	}
}
