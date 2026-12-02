package serverfiles

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
)

func TestARecordThatCannotBeWrittenCarriesItsCode(test *testing.T) {
	blocker := filepath.Join(test.TempDir(), "a file")
	os.WriteFile(blocker, nil, 0o644)
	repository := test.TempDir()
	for _, arguments := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "start"}} {
		command := exec.Command("git", arguments...)
		command.Dir = repository
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
	}
	options := project.LoadOptions{WorkingTree: true, Control: git.Control}
	snapshot := Take(project.Load(context.Background(), repository, options), "jdtls")
	os.WriteFile(filepath.Join(repository, ".classpath"), []byte("by the server"), 0o644)
	project := project.Load(context.Background(), repository, options)
	record := Open(filepath.Join(blocker, "wrote.json"))
	record.KeepSnapshots(map[string]*Snapshot{repository: &snapshot})
	err := record.SortOut(project, true)
	if !errors.Is(err, RecordNotKept) {
		test.Errorf("a record in a folder that is a file gave %v, want the code %v", err, RecordNotKept)
	}
}
