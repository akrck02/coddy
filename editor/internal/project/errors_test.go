package project

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
)

func TestEachErrorCarriesItsCode(test *testing.T) {
	baseNotFound := Load(context.Background(), repositoryOnBranch(test, "main"), LoadOptions{Base: "nowhere", Control: git.Control}).Error
	noBase := Load(context.Background(), repositoryOnBranch(test, "lamp"), LoadOptions{Control: git.Control}).Error
	unread := Load(context.Background(), test.TempDir(), LoadOptions{}).Error
	cases := []struct {
		name string
		err  error
		code error
	}{
		{"a base the repository does not have", baseNotFound, BaseNotFound},
		{"a repository with no usual base branch", noBase, NoBase},
		{"a project with no version control", unread, NoVersionControl},
	}
	for _, kind := range cases {
		if !errors.Is(kind.err, kind.code) {
			test.Errorf("%s gave %v, want the code %v", kind.name, kind.err, kind.code)
		}
	}
}

// repositoryOnBranch makes a repository of one commit, on the branch named.
func repositoryOnBranch(test *testing.T, branch string) string {
	folder := test.TempDir()
	for _, arguments := range [][]string{{"init", "-q", "-b", branch}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "start"}} {
		command := exec.Command("git", arguments...)
		command.Dir = folder
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v\n%s", arguments, err, output)
		}
	}
	return folder
}
