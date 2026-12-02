package navigation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/trail"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// leavingHost is a window that keeps or cancels leaving the file open, and keeps the file opened.
type leavingHost struct {
	leaves bool
	opened workspace.FileReference
	line   int
}

func (host *leavingHost) LeaveFor(file workspace.FileReference, going func()) {
	if host.leaves {
		going()
	}
}
func (host *leavingHost) OpenFileAt(file workspace.FileReference, line int) {
	host.opened, host.line = file, line
}

// harbourNavigator follows names across one project, harbour, through a host that leaves or not.
func harbourNavigator(leaves bool) (*Navigator, *leavingHost) {
	host := &leavingHost{leaves: leaves}
	space := workspace.New("", false)
	space.Projects = []*project.Project{{Name: "harbour", Path: "/harbour"}}
	view := viewer.New(pane.Models{Workspace: &space})
	return NewNavigator(host, pane.Models{Workspace: &space, Toast: &pane.Toast{}}, &view, nil, nil, nil, &Waiting{}), host
}

// keeper is the declaration of Keeper, at line 3 of harbour's keeper.go.
var keeper = languageserver.Location{URI: "file:///harbour/keeper.go", Range: languageserver.Range{Start: languageserver.Position{Line: 2}}}

func TestGoingToADeclarationOpensItAndKeepsThePlaceLeft(test *testing.T) {
	navigator, host := harbourNavigator(true)
	navigator.goToLocation(trail.Spot{Path: "/harbour/quay.go", Line: 7}, keeper)
	if host.opened != (workspace.FileReference{Project: 0, Path: "keeper.go"}) || host.line != 3 {
		test.Errorf("going to Keeper opened %+v at line %d, want harbour's keeper.go at line 3", host.opened, host.line)
	}
	if back, found := navigator.trail.Next(-1); !found || back.Path != "/harbour/quay.go" || back.Line != 7 {
		test.Errorf("the place to go back to is %+v (%t), want quay.go at line 7", back, found)
	}
}

func TestAJumpCancelledOverUnsavedEditsLeavesNoTrail(test *testing.T) {
	navigator, host := harbourNavigator(false)
	navigator.goToLocation(trail.Spot{Path: "/harbour/quay.go", Line: 7}, keeper)
	if _, found := navigator.trail.Next(-1); found || host.line != 0 {
		test.Errorf("a cancelled jump left a place to go back to (%t) or opened line %d", found, host.line)
	}
}

func TestALineOfAFileNotOpenIsReadFromDisk(test *testing.T) {
	path := filepath.Join(test.TempDir(), "lamp.go")
	if err := os.WriteFile(path, []byte("package lamp\n\nvar beam = 2\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	space := workspace.New("", false)
	view := viewer.New(pane.Models{Workspace: &space})
	if line := LineOf(&view, path, 2); line != "var beam = 2" {
		test.Errorf("line 2 of lamp.go is %q, want var beam = 2", line)
	}
	if line := LineOf(&view, path, 9); line != "" {
		test.Errorf("a line past the end is %q, want none", line)
	}
}

func TestAQuestionAnsweredNoLongerWaitsForItsServerStillReading(test *testing.T) {
	var waiting Waiting
	reading := &languageserver.Client{} // never ready: it has not started
	waiting.For(reading)
	if waiting.Server() != reading {
		test.Fatalf("a question asked of a server still reading waits for %v", waiting.Server())
	}
	waiting.Done()
	if waiting.Server() != nil {
		test.Errorf("the answer came and the question still waits for %v", waiting.Server())
	}
}
