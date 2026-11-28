package versioncontrol

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// filesOnDisk is a version control that knows only its files, as a plain folder's does: it
// cannot search, so Search reads the files itself.
type filesOnDisk []string

func (filesOnDisk) Branch(string) (string, error)      { return "", nil }
func (filesOnDisk) DefaultBase(string) (string, error) { return "", nil }
func (files filesOnDisk) Files(context.Context, string) ([]string, error) {
	return files, nil
}
func (filesOnDisk) Changes(context.Context, string, Comparison) ([]Change, error) { return nil, nil }
func (filesOnDisk) ReadAt(folder, _, path string) ([]byte, error)                 { return ReadOnDisk(folder, path) }
func (filesOnDisk) Diff(string, Comparison, Change) (FileDiff, error)             { return FileDiff{}, nil }

// folderWith writes files into a new folder, and gives the folder and their names.
func folderWith(test *testing.T, files map[string]string) (string, filesOnDisk) {
	test.Helper()
	folder := test.TempDir()
	var names filesOnDisk
	for name, content := range files {
		path := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			test.Fatal(err)
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return folder, names
}

// A folder no version control can search, such as one with no git, still has its text found:
// line by line, ignoring case unless the text has a capital, and never inside a binary file.
func TestTheContentSearchFindsTextInAPlainFolder(test *testing.T) {
	folder, files := folderWith(test, map[string]string{
		"notes.txt":       "the harbour\nno match here\nThe Lamp is lit, the lamp again\n",
		"docs/guide.md":   "# Lamp\n",
		"picture.png":     "lamp\x00\x01\x02",
		"docs/unrelated":  "nothing\n",
		"src/harbour.go":  "package harbour\n\nfunc lamp() {}\n",
		"src/lamplighter": "lamplighter\n",
	})
	hits, err := Search(context.Background(), files, folder, "lamp", SearchOptions{WorkingTree: true, Word: true})
	if err != nil {
		test.Fatal(err)
	}
	want := []Hit{
		{Path: "docs/guide.md", Line: 1, Column: 2, Text: "# Lamp"},
		{Path: "notes.txt", Line: 3, Column: 4, Text: "The Lamp is lit, the lamp again"},
		{Path: "src/harbour.go", Line: 3, Column: 5, Text: "func lamp() {}"},
	}
	if !slices.Equal(hits, want) {
		test.Errorf("the hits are %v, want %v", hits, want)
	}
}

// A capital in the text makes the search mind case; the options keep a few lines of each file,
// and only the files asked for.
func TestASearchWithoutAVersionControlKeepsToItsOptions(test *testing.T) {
	folder, files := folderWith(test, map[string]string{
		"a.go":   "Lamp\nlamp\nLamp\nLamp\n",
		"b.txt":  "Lamp\n",
		"c/d.go": "Lamp\n",
	})
	hits, _ := Search(context.Background(), files, folder, "Lamp", SearchOptions{WorkingTree: true, PerFile: 2, Files: []string{"*.go"}})
	var lines []string
	for _, hit := range hits {
		lines = append(lines, hit.Path+":"+string(rune('0'+hit.Line)))
	}
	if want := []string{"a.go:1", "a.go:3", "c/d.go:1"}; !slices.Equal(lines, want) {
		test.Errorf("the lines found are %v, want %v", lines, want)
	}
}

// A search stops when it is cancelled, and says so.
func TestACancelledSearchWithoutAVersionControlStops(test *testing.T) {
	folder, files := folderWith(test, map[string]string{"a.txt": "lamp\n"})
	stop, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Search(stop, files, folder, "lamp", SearchOptions{WorkingTree: true}); err != context.Canceled {
		test.Errorf("a cancelled search gave %v, want context.Canceled", err)
	}
}
