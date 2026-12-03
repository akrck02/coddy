package window

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
)

// A window that reads in the background lists a Kotlin file by the class it declares, once the
// frames after it came into sight have read it.
func TestAFileComingIntoSightIsListedByWhatItDeclaresOnceReadInTheBackground(test *testing.T) {
	folder := makeRepository(test)
	source := filepath.Join(folder, "lighthouse", "src", "Beacon.kt")
	if err := os.WriteFile(source, []byte("package lamp\n\nclass Beacon\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true})
	test.Cleanup(application.servers.Stop)
	window := newWindow(test, application)
	application.sidebar.SetExpanded(sidebar.Row{Kind: sidebar.FolderRow, Project: 0, Path: "src"}, true)
	listed := framesUntil(window, func() bool { return slices.Contains(window.Texts(), "Beacon") })
	if !listed {
		test.Errorf("the sidebar never listed Beacon.kt by its class: it shows %q", window.Texts())
	}
}
