package git

import (
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// StateFolders are the repository's own git folder (HEAD and index; a worktree's under the
// common one), the common folder (packed-refs) and every folder of its refs.
func (control) StateFolders(repository string) []string {
	output, err := runText(repository, "rev-parse", "--git-dir", "--git-common-dir")
	lines := strings.Split(output, "\n")
	if err != nil || len(lines) != 2 {
		return nil
	}
	var folders []string
	for _, line := range lines {
		if !filepath.IsAbs(line) {
			line = filepath.Join(repository, line)
		}
		folder := filepath.Clean(line)
		if len(folders) == 0 || folders[0] != folder {
			folders = append(folders, folder)
		}
	}
	common := folders[len(folders)-1]
	// a folder of refs that cannot be read is left out: the common folder still tells of packed refs
	_ = filepath.WalkDir(filepath.Join(common, "refs"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			folders = append(folders, path)
		}
		return nil
	})
	return folders
}

// StateStamp names the files directly in the folders by their names, times and sizes, leaving out
// the subfolders and the files git writes without changing what is read (stateNoise).
func (control) StateStamp(folders []string) (string, time.Time) {
	hash := fnv.New64a()
	var newest time.Time
	for _, folder := range folders {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return "", time.Time{}
		}
		for _, entry := range entries {
			if entry.IsDir() || stateNoise(entry.Name()) {
				continue
			}
			information, err := entry.Info()
			if err != nil {
				continue // removed while read: what replaces it is told by the next change
			}
			written := information.ModTime()
			newest = later(newest, written)
			hash.Write([]byte(folder + "/" + entry.Name() + " " + strconv.FormatInt(written.UnixNano(), 10) + " " + strconv.FormatInt(information.Size(), 10) + "\n"))
		}
	}
	return strconv.FormatUint(hash.Sum64(), 16), newest
}

// stateNoise tells whether a file of a git folder changes without changing what Coddy reads: a
// lock, or what a commit, a fetch or a merge leaves for itself.
func stateNoise(name string) bool {
	switch name {
	case "COMMIT_EDITMSG", "FETCH_HEAD", "ORIG_HEAD", "AUTO_MERGE", "gc.pid", "gc.log":
		return true
	}
	return strings.HasSuffix(name, ".lock")
}

// later is the later of two times.
func later(one, other time.Time) time.Time {
	if other.After(one) {
		return other
	}
	return one
}
