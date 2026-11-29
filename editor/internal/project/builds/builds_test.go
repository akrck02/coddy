package builds

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestProjectsAreLinkedByWhatTheyPublish(test *testing.T) {
	links := Links([]Build{
		{Publishes: []string{"org.lighthouse:lamp"}},
		{Publishes: []string{"org.harbour:quay"}, Depends: []string{"org.lighthouse:lamp", "org.other:rope"}},
		{Depends: []string{"org.harbour:quay", "org.lighthouse:lamp"}},
	})
	if len(links[0]) != 0 || !slices.Equal(links[1], []int{0}) || !slices.Equal(links[2], []int{0, 1}) {
		test.Errorf("the links are %v", links)
	}
}

// pomReader is a reader of pom.xml files that writes into target.
type pomReader struct{}

func (pomReader) Files() []string         { return []string{"pom.xml"} }
func (pomReader) OutputFolders() []string { return []string{"target"} }
func (pomReader) Read(folder string, files []File) Build {
	var build Build
	for _, file := range files {
		build.Publishes = append(build.Publishes, file.Path)
	}
	return build
}

func TestAReaderReadsItsFilesButNotThoseInItsOutputOrHidden(test *testing.T) {
	folder := test.TempDir()
	paths := []string{"pom.xml", "lamp/pom.xml", "target/pom.xml", ".cache/pom.xml", "build/pom.xml", "notes.txt"}
	for _, path := range paths {
		full := filepath.Join(folder, filepath.FromSlash(path))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, nil, 0o644)
	}
	build := Read(folder, paths, []Reader{pomReader{}})
	if want := []string{"build/pom.xml", "lamp/pom.xml", "pom.xml"}; !slices.Equal(build.Publishes, want) {
		test.Errorf("the reader read %v, want %v", build.Publishes, want)
	}
}
