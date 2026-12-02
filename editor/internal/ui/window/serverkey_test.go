package window

import (
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
)

// A server runs in its project's root whatever its name holds: a name is a program's file name,
// which may hold a space, as a root may.
func TestAServerWhoseNameHoldsASpaceRunsInItsProjectsRoot(test *testing.T) {
	log := filepath.Join(test.TempDir(), "log")
	servers := fakeGo(test, log)
	servers[0].Name = "fake ls"
	application := readerWithServers(test, "lighthouse/src/lamp.go", servers)
	window := newWindow(test, application)
	root := application.workspace.Projects[0].Path
	key := fleet.Key(servers[0], root)
	framesUntil(window, func() bool { return application.servers.Running(key) != nil })
	running := application.servers.Running(key)
	if running == nil {
		test.Fatalf("no server runs under %q: the panel says %q", key, serversSay(application))
	}
	if running.Root != root {
		test.Errorf("the server runs in %q, want its project's root %q", running.Root, root)
	}
}
