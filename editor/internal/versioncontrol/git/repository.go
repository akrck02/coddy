package git

import (
	"context"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Branch is the name of the branch checked out, or a short commit when the head is detached.
func (control) Branch(repository string) (string, error) {
	branch, err := runText(repository, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", nil // a repository without commits has no branch to name yet, which is no failure
	}
	if branch == "HEAD" {
		short, _ := runText(repository, "rev-parse", "--short", "HEAD")
		return "detached at " + short, nil
	}
	return branch, nil
}

// baseCandidates are the usual bases, best first: a remote's copy before a local branch, which may be stale.
var baseCandidates = []string{
	"origin/main", "origin/master", "main", "master", "origin/develop", "develop",
}

// DefaultBase is the remote's default branch when known, or else the first of baseCandidates that exists.
func (control) DefaultBase(repository string) (string, error) {
	if remoteHead, err := runText(repository, "symbolic-ref", "-q", "--short", "refs/remotes/origin/HEAD"); err == nil && remoteHead != "" {
		return remoteHead, nil
	}
	for _, candidate := range baseCandidates {
		if Control.HasRevision(repository, candidate) {
			return candidate, nil
		}
	}
	return "", nil
}

// HasRevision tells whether a branch, tag or commit names a commit in this repository.
func (control) HasRevision(repository, revision string) bool {
	if revision == "" {
		return false
	}
	_, err := runText(repository, "rev-parse", "--verify", "--quiet", "--end-of-options", revision+"^{commit}")
	return err == nil
}

// MergeBase is the commit where head left the base, so later changes on the base are not counted.
func (control) MergeBase(repository, head, base string) (string, error) {
	return runText(repository, "merge-base", "--end-of-options", head, base)
}

// CommitsAhead counts the commits on head since mergeBase.
func (control) CommitsAhead(repository, mergeBase, head string) int {
	text, err := runText(repository, "rev-list", "--count", mergeBase+".."+head)
	if err != nil {
		return 0
	}
	count, _ := strconv.Atoi(text)
	return count
}

// Files lists the working tree's tracked files, but those deleted from disk, and the
// untracked ones not ignored.
func (control) Files(stop context.Context, repository string) ([]string, error) {
	tracked, err := runStoppable(stop, repository, "ls-files", "-z", "--cached")
	if err != nil {
		return nil, err
	}
	deleted, err := runStoppable(stop, repository, "ls-files", "-z", "--deleted")
	if err != nil {
		return nil, err
	}
	untracked, err := runStoppable(stop, repository, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	gone := map[string]bool{}
	for _, path := range splitNull(deleted) {
		gone[path] = true
	}
	files := slices.DeleteFunc(splitNull(tracked), func(path string) bool { return gone[path] })
	return append(files, splitNull(untracked)...), nil
}

// UntrackedFolders are the folders git neither tracks nor ignores, empty ones included, and every
// folder inside them but those it ignores, as a .gitignore inside one may.
func (control) UntrackedFolders(stop context.Context, repository string) ([]string, error) {
	tops, err := listedFolders(stop, repository, "--exclude-standard")
	if err != nil || len(tops) == 0 {
		return nil, err
	}
	ignored, err := listedFolders(stop, repository, append([]string{"--ignored", "--exclude-standard", "--"}, tops...)...)
	if err != nil {
		return nil, err
	}
	var folders []string
	for _, top := range tops {
		// a folder that cannot be read is left out: the folder above it tells of its change
		_ = filepath.WalkDir(filepath.Join(repository, filepath.FromSlash(top)), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return nil
			}
			folder, _ := filepath.Rel(repository, path)
			if folder = filepath.ToSlash(folder); slices.Contains(ignored, folder) || entry.Name() == Marker {
				return filepath.SkipDir
			}
			folders = append(folders, folder)
			return nil
		})
	}
	return folders, nil
}

// listedFolders are the folders git lists among the files it does not track, as ls-files
// --directory gives them: each without the ones inside it, as a slash path with no slash after.
func listedFolders(stop context.Context, repository string, options ...string) ([]string, error) {
	output, err := runStoppable(stop, repository, append([]string{"ls-files", "-z", "--others", "--directory"}, options...)...)
	if err != nil {
		return nil, err
	}
	var folders []string
	for _, path := range splitNull(output) {
		if folder, isFolder := strings.CutSuffix(path, "/"); isFolder {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

// ReadAt reads a file as it was in a commit.
func (control) ReadAt(repository, revision, path string) ([]byte, error) {
	return run(repository, "cat-file", "blob", revision+":"+path)
}

func splitNull(output []byte) []string {
	text := strings.TrimSuffix(string(output), "\x00")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\x00")
}
