package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
)

// A reading's StateStamp is the version control's state after the reading, so the index event of
// the reading's own git diff is known as its own. git diff rewrites the index once after a file is
// touched with its text unchanged: the stamp kept must be the index as that left it.
func TestAReadingKeepsTheStateItsOwnReadsLeft(test *testing.T) {
	folder := test.TempDir()
	gitIn := func(arguments ...string) {
		command := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, arguments...)...)
		command.Dir = folder
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
	}
	lamp := filepath.Join(folder, "lamp.txt")
	gitIn("init", "-q", "-b", "main")
	if err := os.WriteFile(lamp, []byte("on\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	gitIn("add", ".")
	gitIn("commit", "-q", "-m", "start")
	time.Sleep(1100 * time.Millisecond) // past git's racy second, as a file touched a moment later
	if err := os.WriteFile(lamp, []byte("on\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	read := Load(context.Background(), folder, LoadOptions{Control: git.Control, WorkingTree: true})
	if read.Error != nil {
		test.Fatal(read.Error)
	}
	if now := git.Control.StateStamp(folder); read.StateStamp != now {
		test.Errorf("the reading kept the state %q, but its own reads left %q: their index event is taken for a change", read.StateStamp, now)
	}
}
