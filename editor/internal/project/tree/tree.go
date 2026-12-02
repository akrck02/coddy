// Package tree lays a project's files out as folders, as on disk or as a language's Layout says.
package tree

import (
	"path"
	"sort"
	"strings"
)

// Folder is a folder of a project's tree; a chain of lone folders is one Folder named by the
// whole chain ("src/main/java/com/example").
type Folder struct {
	Name    string // or the chain's names joined by "/"
	Path    string // from the project's top, without a trailing "/"
	Folders []*Folder
	Files   []string // directly inside it
	Changed int      // changed files inside it, at any depth
	Role    FolderRole
	// IsProject: a project's place inside a plain folder, never joined into a chain
	IsProject bool
}

// Build makes a tree of folders from file paths, counting the changed ones in each folder.
func Build(paths []string, isChanged func(path string) bool) *Folder {
	root := BuildFolders(paths, isChanged)
	for _, child := range root.Folders {
		compress(child)
	}
	return root
}

// BuildAround makes a plain folder's tree with an empty folder at each place of a project inside it.
func BuildAround(paths, places []string, isChanged func(path string) bool) *Folder {
	root := BuildFolders(paths, isChanged)
	byPath := map[string]*Folder{}
	indexFolders(root, byPath)
	for _, place := range places {
		folderOf(byPath, place).IsProject = true
	}
	sortFolder(root)
	for _, child := range root.Folders {
		compress(child)
	}
	return root
}

func indexFolders(folder *Folder, byPath map[string]*Folder) {
	byPath[folder.Path] = folder
	for _, child := range folder.Folders {
		indexFolders(child, byPath)
	}
}

// BuildFolders lays the paths out as nested folders, sorted, one per level, with no chain joined.
func BuildFolders(paths []string, isChanged func(path string) bool) *Folder {
	root := &Folder{}
	byPath := map[string]*Folder{"": root}
	for _, path := range paths {
		parent := folderOf(byPath, parentPath(path))
		parent.Files = append(parent.Files, path)
		if isChanged != nil && isChanged(path) {
			for folderPath := parentPath(path); ; folderPath = parentPath(folderPath) {
				byPath[folderPath].Changed++
				if folderPath == "" {
					break
				}
			}
		}
	}
	sortFolder(root)
	return root
}

// folderOf finds or makes the folder at a path, and the folders above it.
func folderOf(byPath map[string]*Folder, slashed string) *Folder {
	if folder, known := byPath[slashed]; known {
		return folder
	}
	parent := folderOf(byPath, parentPath(slashed))
	folder := &Folder{Name: path.Base(slashed), Path: slashed}
	parent.Folders = append(parent.Folders, folder)
	byPath[slashed] = folder
	return folder
}

func sortFolder(folder *Folder) {
	sort.Slice(folder.Folders, func(first, second int) bool {
		return strings.ToLower(folder.Folders[first].Name) < strings.ToLower(folder.Folders[second].Name)
	})
	sort.Slice(folder.Files, func(first, second int) bool {
		return strings.ToLower(path.Base(folder.Files[first])) < strings.ToLower(path.Base(folder.Files[second]))
	})
	for _, child := range folder.Folders {
		sortFolder(child)
	}
}

// compress joins a folder with its only child while it holds no files, unless either is a project's.
func compress(folder *Folder) {
	for !folder.IsProject && len(folder.Files) == 0 && len(folder.Folders) == 1 && !folder.Folders[0].IsProject {
		only := folder.Folders[0]
		folder.Name += "/" + only.Name
		folder.Path = only.Path
		folder.Folders = only.Folders
		folder.Files = only.Files
	}
	for _, child := range folder.Folders {
		compress(child)
	}
}

func parentPath(path string) string {
	slash := strings.LastIndexByte(path, '/')
	if slash < 0 {
		return ""
	}
	return path[:slash]
}

// BaseName is the last part of a path.
func BaseName(slashed string) string { return path.Base(slashed) }

// FolderRole is what a folder is to a build tool, as IntelliJ marks it in its project tree.
type FolderRole int

const (
	PlainFolder      FolderRole = iota
	ModuleFolder                // holds a Gradle or Maven build file
	SourceRoot                  // src/main/java, src/main/kotlin…: its folders are packages
	TestRoot                    // the same for tests
	ResourceRoot                // src/main/resources, an Android res folder
	TestResourceRoot            // src/test/resources
	PackageFolder               // a package inside a source root
)

// Walk visits a folder's files in the order a tree shows them: its folders' files first.
func (folder *Folder) Walk(visit func(path string)) {
	for _, child := range folder.Folders {
		child.Walk(visit)
	}
	for _, path := range folder.Files {
		visit(path)
	}
}
