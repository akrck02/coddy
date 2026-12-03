// Package machine says what this computer has to give: room on a disk, the size of a folder, the
// memory a process holds. It knows nothing of Coddy.
package machine

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// FreeSpace is how many bytes are free on a folder's disk; the folder need not exist yet.
func FreeSpace(folder string) (uint64, error) {
	for {
		var disk syscall.Statfs_t
		err := syscall.Statfs(folder, &disk)
		if err == nil {
			return disk.Bavail * uint64(disk.Bsize), nil
		}
		parent := filepath.Dir(folder)
		if !os.IsNotExist(err) || parent == folder {
			return 0, err
		}
		folder = parent
	}
}

// FolderSize is how many bytes the files under a folder take; 0 when there is none.
func FolderSize(folder string) int64 {
	var size int64
	_ = filepath.WalkDir(folder, func(_ string, entry fs.DirEntry, err error) error { // skips what it cannot read, so never fails
		if err != nil || entry.IsDir() {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			size += info.Size()
		}
		return nil
	})
	return size
}
