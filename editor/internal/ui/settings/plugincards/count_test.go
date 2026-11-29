package plugincards

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
)

// pluginAdding is an installed plugin that contributes what is given.
func pluginAdding(added manifest.Contributions) *plugins.Plugin {
	return &plugins.Plugin{Manifest: manifest.Manifest{Contributes: added}}
}

// A plugin whose plugin.json could not be read adds nothing, and shows in every chip so it is seen.
func TestEachChipCountsThePluginsOfItsCategoryAndThoseThatAddNothing(test *testing.T) {
	installed := []*plugins.Plugin{
		pluginAdding(manifest.Contributions{LanguageServer: &manifest.LanguageServer{}}),
		pluginAdding(manifest.Contributions{VersionControl: &manifest.VersionControlContribution{}, Actions: []manifest.Action{{ID: "polish"}}}),
		pluginAdding(manifest.Contributions{}),
	}
	var section Section
	// All, Languages, Version control, Review, Actions, Modes
	want := []string{"3", "2", "2", "1", "2", "1"}
	if counts := section.countPlugins(installed); !slices.Equal(counts, want) {
		test.Errorf("the chips count %v, want %v", counts, want)
	}
}
