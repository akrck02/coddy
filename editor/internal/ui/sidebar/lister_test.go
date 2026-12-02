package sidebar

import (
	"fmt"
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// usesListing chooses one file of each project and lists the projects in its own order, as the
// uses mode does.
type usesListing struct{ order []int }

func (usesListing) Name() string            { return "Uses" }
func (usesListing) ChangesOnly() bool       { return false }
func (usesListing) Decorate(Row) Decoration { return Decoration{} }
func (usesListing) ListedFiles(project int) ([]string, bool) {
	return []string{[]string{"src/lamp.go", "pier.go"}[project]}, true
}
func (listing usesListing) ProjectOrder() []int { return listing.order }

func TestAListingThatChoosesItsFilesListsTheProjectsInItsOrder(test *testing.T) {
	sidebar, window := newTestSidebar(lighthouse(), harbour())
	sidebar.SetListing(usesListing{order: []int{1, 0}})
	sidebar.Rebuild(window)
	var projects []string
	for _, row := range sidebar.Rows {
		if row.Kind == ProjectRow {
			projects = append(projects, row.Label)
		}
	}
	if got := fmt.Sprint(projects); got != "[harbour lighthouse]" {
		test.Errorf("the projects are listed %s, want harbour first, as the listing orders them", got)
	}
}

func TestOnlyAReadProjectWithoutChangesIsQuiet(test *testing.T) {
	changed := harbour()
	changed.Changes = []versioncontrol.Change{{Path: "pier.go", Status: versioncontrol.Modified}}
	sidebar, _ := newTestSidebar(lighthouse(), changed)
	for _, row := range sidebar.Rows {
		if row.Kind == ProjectRow && row.Quiet != (row.Label == "lighthouse") {
			test.Errorf("%s is quiet: %t; only lighthouse, read and unchanged, should be", row.Label, row.Quiet)
		}
	}
}
