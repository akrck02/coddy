package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// repository is a folder found to be a project, with the plain folder it was found in, if any.
type repository struct {
	path    string
	control versioncontrol.VersionControl
	root    string
}

// discover turns opened folders into projects: a repository is itself; any other folder is a plain
// project showing the repositories inside it, unless it holds nothing else. No project is given twice.
func (workspace *Workspace) discover(folders []string) []repository {
	seen := map[string]bool{}
	var found []repository
	for _, project := range workspace.Projects {
		found = append(found, repository{path: project.Path, control: project.Control})
	}
	known := len(found)
	for _, folder := range folders {
		absolute, err := filepath.Abs(folder)
		if err != nil {
			continue // a folder with no absolute path cannot be read
		}
		before := len(found)
		searched := 0
		inside := workspace.repositoriesUnder(absolute, repositoryDepth, &searched)
		for _, candidate := range inside {
			if !seen[candidate.path] {
				seen[candidate.path] = true
				found = append(found, candidate)
			}
		}
		_, isRepository := workspace.repositoryAt(absolute)
		if isRepository || seen[absolute] || !isFolder(absolute) || insideAny(absolute, found[:before]) {
			continue
		}
		places := placesIn(absolute, inside)
		if len(places) > 0 && !holdsMore(absolute, places) {
			continue // a folder of repositories alone lists only them
		}
		seen[absolute] = true
		for index := before; index < len(found); index++ {
			found[index].root = absolute
		}
		found = append(found, repository{path: absolute, control: &codebase.FolderControl{LeftOut: places}})
	}
	return found[known:]
}

// placesIn are the repositories' paths relative to a folder, with slashes.
func placesIn(folder string, repositories []repository) []string {
	places := make([]string, 0, len(repositories))
	for _, inside := range repositories {
		if relative, err := filepath.Rel(folder, inside.path); err == nil {
			places = append(places, filepath.ToSlash(relative))
		}
	}
	return places
}

// holdsMore tells whether a folder holds anything visible besides the repositories at places.
func holdsMore(folder string, places []string) bool {
	return holdsMoreAt(folder, "", places)
}

func holdsMoreAt(folder, at string, places []string) bool {
	entries, err := os.ReadDir(filepath.Join(folder, filepath.FromSlash(at)))
	if err != nil {
		return false // a folder that cannot be read shows nothing more
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := strings.TrimPrefix(at+"/"+entry.Name(), "/")
		switch {
		case !entry.IsDir():
			return true
		case slices.Contains(places, path):
		case slices.ContainsFunc(places, func(place string) bool { return strings.HasPrefix(place, path+"/") }):
			if holdsMoreAt(folder, path, places) {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func insideAny(folder string, projects []repository) bool {
	for _, project := range projects {
		relative, err := filepath.Rel(project.path, folder)
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

const (
	// repositoryDepth finds a download unpacked as folder/folder/repository.
	repositoryDepth = 3
	// searchedFolderLimit keeps a home folder opened by mistake from reading the whole disk.
	searchedFolderLimit = 2000
)

// repositoriesUnder finds the repositories in a folder, itself included, by name, skipping hidden
// folders and those inside a repository; searched counts the folders read.
func (workspace *Workspace) repositoriesUnder(folder string, depth int, searched *int) []repository {
	if control, isRepository := workspace.repositoryAt(folder); isRepository {
		return []repository{{path: folder, control: control}}
	}
	if depth == 0 || *searched >= searchedFolderLimit {
		return nil
	}
	*searched++
	var found []repository
	for _, inside := range foldersInside(folder) {
		found = append(found, workspace.repositoriesUnder(inside, depth-1, searched)...)
	}
	return found
}

// repositoryAt is the version control of the first marker a folder holds.
func (workspace *Workspace) repositoryAt(folder string) (versioncontrol.VersionControl, bool) {
	for _, marked := range workspace.Marked {
		if _, err := os.Stat(filepath.Join(folder, marked.Marker)); err == nil {
			return marked.Control, true
		}
	}
	return nil, false
}

func isFolder(path string) bool {
	information, err := os.Stat(path)
	return err == nil && information.IsDir()
}

// foldersInside lists the visible folders directly inside a folder, sorted by name.
func foldersInside(folder string) []string {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}
	var inside []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			inside = append(inside, filepath.Join(folder, entry.Name()))
		}
	}
	sort.Strings(inside)
	return inside
}
