package project

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

func TestEachProjectSearchedKeepsItsHitsInItsPlaceAndOneWithoutControlHasNone(test *testing.T) {
	folders := []string{test.TempDir(), test.TempDir()}
	for position, words := range []string{"the lamp is on", "no light here"} {
		if err := os.WriteFile(filepath.Join(folders[position], "notes.txt"), []byte(words), 0o644); err != nil {
			test.Fatal(err)
		}
	}
	projects := []*Project{
		{Path: folders[1], Control: &FolderControl{}},
		{Path: folders[0]},
		{Path: folders[0], Control: &FolderControl{}},
	}
	read := func(_ context.Context, reading func()) bool { reading(); return true }
	found := SearchEach(context.Background(), read, projects, "lamp", versioncontrol.SearchOptions{WorkingTree: true})
	if len(found) != 3 || len(found[0]) != 0 || len(found[1]) != 0 || len(found[2]) != 1 {
		test.Fatalf("the hits are %v, want one, in the third project only", found)
	}
	if hit := found[2][0]; hit.Path != "notes.txt" || hit.Line != 1 {
		test.Errorf("the hit is %+v, want notes.txt at line 1", hit)
	}
}
