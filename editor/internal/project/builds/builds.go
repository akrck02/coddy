// Package builds reads, as text and running nothing, what a project's builds publish and depend on.
package builds

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Build is what a project's build files say, as coordinates ("group:artifact"), and what it could
// not read, such as a coordinate made in code.
type Build struct {
	Publishes     []string
	Depends       []string
	NotUnderstood []string
}

// Reader reads the build files of one build system (Gradle, Maven).
type Reader interface {
	// Files are the names of its build files: "pom.xml".
	Files() []string
	// OutputFolders are the folders its tool writes, whose files are never read: "target".
	OutputFolders() []string
	// Read is what its files say; folder names the project when its build does not.
	Read(folder string, files []File) Build
}

// File is a build file, its path relative to the project and with slashes.
type File struct {
	Path    string
	Content []byte
}

// Read reads a project's build files among its files, at any depth outside hidden folders and
// each reader's output.
func Read(folder string, files []string, readers []Reader) Build {
	var build Build
	for _, reader := range readers {
		read := reader.Read(folder, readFiles(folder, files, reader))
		build.Publishes = append(build.Publishes, read.Publishes...)
		build.Depends = append(build.Depends, read.Depends...)
		build.NotUnderstood = append(build.NotUnderstood, read.NotUnderstood...)
	}
	build.tidy()
	return build
}

// readFiles reads a reader's build files; an unreadable one is left out, as if missing.
func readFiles(folder string, files []string, reader Reader) []File {
	var read []File
	names, outputs := reader.Files(), reader.OutputFolders()
	for _, path := range files {
		if leftOut(path, outputs) || !slices.Contains(names, filepath.Base(path)) {
			continue
		}
		content, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(path)))
		if err == nil {
			read = append(read, File{Path: path, Content: content})
		}
	}
	return read
}

// leftOut tells whether a file is in a hidden folder or one of the outputs.
func leftOut(path string, outputs []string) bool {
	for _, part := range strings.Split(path, "/") {
		if slices.Contains(outputs, part) || strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

// tidy sorts each list and drops what is twice in it.
func (build *Build) tidy() {
	for _, list := range []*[]string{&build.Publishes, &build.Depends, &build.NotUnderstood} {
		sort.Strings(*list)
		*list = withoutRepeats(*list)
	}
}

func withoutRepeats(list []string) []string {
	var kept []string
	for index, each := range list {
		if index == 0 || each != list[index-1] {
			kept = append(kept, each)
		}
	}
	return kept
}

// Links are, by project index, the indexes of the projects publishing what each depends on.
func Links(projects []Build) [][]int {
	publisher := map[string]int{}
	for index, build := range projects {
		for _, coordinate := range build.Publishes {
			publisher[coordinate] = index
		}
	}
	links := make([][]int, len(projects))
	for index, build := range projects {
		seen := map[int]bool{}
		for _, coordinate := range build.Depends {
			if other, found := publisher[coordinate]; found && other != index && !seen[other] {
				seen[other] = true
				links[index] = append(links[index], other)
			}
		}
		sort.Ints(links[index])
	}
	return links
}
