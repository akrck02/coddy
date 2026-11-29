// Package datafolder keeps a language server's data folder: the indexes it builds, how long it
// last took to read the projects, and the models of the projects it imported, read back in their
// stead while their builds stay the same. It runs no server: the fleet calls it before a server
// starts and once its import settles.
package datafolder

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/machine"
)

// indexName matches an index folder, named by a 32-digit hexadecimal hash of its workspace folders.
// Nothing else in a data folder is removed, but its Index.Retired.
var indexName = regexp.MustCompile(`^[0-9a-f]{32}$`)

// indexRest is how long an index must go unwritten before removal, so another window's is safe.
const indexRest = 10 * time.Minute

// PruneIndexes removes a server's oldest indexes, keeping its Index.Keep most recent, and gives the
// folders removed: kotlin-lsp builds one index of gigabytes per set of folders.
func PruneIndexes(dataFolder string, server languageserver.Server, now time.Time) ([]string, error) {
	if dataFolder == "" || server.Index.Folder == "" || server.Index.Keep <= 0 {
		return nil, nil
	}
	indexes := indexesOf(filepath.Join(dataFolder, server.Index.Folder))
	sort.Slice(indexes, func(first, second int) bool { return indexes[first].used.After(indexes[second].used) })
	old := indexes[min(server.Index.Keep, len(indexes)):]
	for _, name := range server.Index.Retired {
		if path := filepath.Join(dataFolder, name); name != "" && name != server.Index.Folder {
			if _, err := os.Stat(path); err == nil {
				old = append(old, index{path, lastWritten(path)})
			}
		}
	}
	var removed []string
	for _, each := range old {
		if now.Sub(each.used) < indexRest {
			continue
		}
		if err := os.RemoveAll(each.path); err != nil {
			return removed, err
		}
		removed = append(removed, each.path)
	}
	return removed, nil
}

type index struct {
	path string
	used time.Time
}

// indexesOf are the indexes in a folder of indexes, none when there is no such folder yet.
func indexesOf(folder string) []index {
	entries, _ := os.ReadDir(folder)
	var indexes []index
	for _, entry := range entries {
		if entry.IsDir() && indexName.MatchString(entry.Name()) {
			path := filepath.Join(folder, entry.Name())
			indexes = append(indexes, index{path, lastWritten(path)})
		}
	}
	return indexes
}

// IndexFolder is where a server keeps the index of its starting folders, named by their hash.
func IndexFolder(dataFolder string, server languageserver.Server, folders []string) string {
	if server.Index.Folder == "" {
		return dataFolder
	}
	hash := md5.Sum([]byte(strings.Join(folders, "\n")))
	return filepath.Join(dataFolder, server.Index.Folder, hex.EncodeToString(hash[:]))
}

// lastWritten is when anything in a folder, six levels down at most, was written last: an index's
// database files change while a server reads with it.
func lastWritten(folder string) time.Time {
	var last time.Time
	_ = filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error { // skips what it cannot read
		if err != nil {
			return nil
		}
		if info, infoErr := entry.Info(); infoErr == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
		relative, _ := filepath.Rel(folder, path)
		if entry.IsDir() && depth(relative) >= 6 {
			return filepath.SkipDir
		}
		return nil
	})
	return last
}

// depth is how many folders deep a relative path is.
func depth(relative string) int {
	if relative == "." {
		return 0
	}
	count := 1
	for _, character := range relative {
		if character == filepath.Separator {
			count++
		}
	}
	return count
}

// IndexesSize is how many bytes a server's indexes take in its data folder.
func IndexesSize(dataFolder string, server languageserver.Server) int64 {
	if server.Index.Folder == "" || dataFolder == "" {
		return 0
	}
	return machine.FolderSize(filepath.Join(dataFolder, server.Index.Folder))
}
