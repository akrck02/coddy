package languageserver

import (
	"path/filepath"
	"testing"
)

func TestTheFreeSpaceOfAFolderNotMadeYetIsThatOfItsDisk(test *testing.T) {
	folder := test.TempDir()
	free, err := FreeSpace(filepath.Join(folder, "kotlin-lsp", "workspaces"))
	if err != nil || free == 0 {
		test.Errorf("free space %d (%v)", free, err)
	}
}
