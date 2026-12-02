package project

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// FolderControl reads a folder no version control knows: every file on disk, and no change.
// LeftOut are the repositories inside it, by path with slashes, whose files it does not list.
type FolderControl struct {
	LeftOut []string
}

// folderFileLimit keeps a home folder opened by mistake from walking the whole disk.
const folderFileLimit = 50000

// folderBase stands for a plain folder's base, which it lacks, to avoid the no-base error.
const folderBase = "disk"

// Branch is none: a plain folder has no branches.
func (*FolderControl) Branch(string) (string, error) { return "", nil }

// DefaultBase is folderBase, a name for the disk, as a plain folder has no history to compare with.
func (*FolderControl) DefaultBase(string) (string, error) { return folderBase, nil }

// Files are the files under the folder, with slashes, leaving out hidden ones and LeftOut.
func (control *FolderControl) Files(stop context.Context, folder string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil // an unreadable folder is left out, as a hidden one is
		}
		if stop.Err() != nil || len(files) >= folderFileLimit {
			return filepath.SkipAll
		}
		if path == folder {
			return nil
		}
		relative, _ := filepath.Rel(folder, path) // path is under folder, so it always has one
		relative = filepath.ToSlash(relative)
		if strings.HasPrefix(entry.Name(), ".") || slices.Contains(control.LeftOut, relative) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() {
			files = append(files, relative)
		}
		return nil
	})
	return files, err
}

// Changes are none: with no history, nothing in a plain folder is a change.
func (*FolderControl) Changes(context.Context, string, versioncontrol.Comparison) ([]versioncontrol.Change, error) {
	return nil, nil
}

// ReadAt is the file on disk: a plain folder keeps no other revision.
func (*FolderControl) ReadAt(folder, _, path string) ([]byte, error) {
	return os.ReadFile(filepath.Join(folder, filepath.FromSlash(path)))
}

// Diff is empty, as no file of a plain folder changed.
func (*FolderControl) Diff(string, versioncontrol.Comparison, versioncontrol.Change) (versioncontrol.FileDiff, error) {
	return versioncontrol.FileDiff{}, nil
}

// IsPlainFolder tells whether the project is a plain folder, read with no version control.
func (project *Project) IsPlainFolder() bool {
	_, plain := project.Control.(*FolderControl)
	return plain
}
