package tree

import (
	"slices"
	"testing"
)

func TestAChainOfLoneFoldersIsOneFolder(test *testing.T) {
	tree := Build([]string{"src/main/java/com/lamp/Lamp.java", "src/main/java/com/lamp/Beam.java", "README.md"},
		func(path string) bool { return path == "README.md" || path == "src/main/java/com/lamp/Beam.java" })
	if tree.Changed != 2 || len(tree.Folders) != 1 || len(tree.Files) != 1 {
		test.Fatalf("root: %+v", tree)
	}
	folder := tree.Folders[0]
	if folder.Name != "src/main/java/com/lamp" || folder.Changed != 1 || len(folder.Files) != 2 {
		test.Errorf("folder: %+v", folder)
	}
}

// No chain of lone folders swallows a project's folder.
func TestAPlainFoldersTreeHasAPlaceForEachProjectInside(test *testing.T) {
	tree := BuildAround([]string{"guide.pdf"}, []string{"archive/projects/harbour"}, nil)
	if len(tree.Folders) != 1 {
		test.Fatalf("the top holds %d folders, want 1", len(tree.Folders))
	}
	chain := tree.Folders[0]
	if chain.Name != "archive/projects" || len(chain.Folders) != 1 {
		test.Fatalf("the top's folder is %q with %d folders, want archive/projects with 1", chain.Name, len(chain.Folders))
	}
	if place := chain.Folders[0]; !place.IsProject || place.Path != "archive/projects/harbour" || place.Name != "harbour" {
		test.Errorf("the place is %+v, want harbour, the place of a project", place)
	}
}

// n and m go through changed files as the sidebar lists them, so a folder's files come after its folders'.
func TestAWalkVisitsAFoldersFilesAfterThoseOfItsFolders(test *testing.T) {
	var visited []string
	Build([]string{"README.md", "src/lamp.go", "src/beam/beam.go"}, nil).Walk(func(path string) {
		visited = append(visited, path)
	})
	want := []string{"src/beam/beam.go", "src/lamp.go", "README.md"}
	if !slices.Equal(visited, want) {
		test.Errorf("visited %q, want %q", visited, want)
	}
}
