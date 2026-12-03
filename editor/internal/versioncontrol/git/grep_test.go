package git

import (
	"context"
	"errors"
	"fmt"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func gitRepository(test *testing.T) string {
	test.Helper()
	folder := test.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "lamp.txt"), []byte("the lamp is on\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	for _, arguments := range [][]string{{"init", "-q"}, {"add", "."},
		{"-c", "user.name=keeper", "-c", "user.email=keeper@example.com", "commit", "-q", "-m", "lamp"}} {
		command := exec.Command("git", arguments...)
		command.Dir = folder
		if output, err := command.CombinedOutput(); err != nil {
			test.Fatalf("git %v: %v %s", arguments, err, output)
		}
	}
	return folder
}

func TestASearchThatFindsNothingIsEmptyAndOneThatFailsSaysSo(test *testing.T) {
	repository := gitRepository(test)
	hits, err := Control.Search(context.Background(), repository, "beacon", versioncontrol.SearchOptions{})
	if err != nil || len(hits) != 0 {
		test.Errorf("searching for what is not there gave %v, %v", hits, err)
	}
	if _, err := Control.Search(context.Background(), test.TempDir(), "lamp", versioncontrol.SearchOptions{}); !errors.Is(err, CommandFailed) {
		test.Errorf("searching a folder that is no repository gave %v", err)
	}
	if hits, err := Control.Search(context.Background(), repository, "lamp", versioncontrol.SearchOptions{}); err != nil || len(hits) != 1 {
		test.Errorf("searching for the lamp gave %v, %v", hits, err)
	}
}

func TestACancelledSearchStops(test *testing.T) {
	stop, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Control.Search(stop, gitRepository(test), "lamp", versioncontrol.SearchOptions{}); !errors.Is(err, context.Canceled) {
		test.Errorf("a cancelled search gave %v", err)
	}
}

func TestTheLongestCommandsStopWhenTheirWorkIsCancelled(test *testing.T) {
	repository := gitRepository(test)
	stop, cancel := context.WithCancel(context.Background())
	cancel()
	comparison := versioncontrol.Comparison{MergeBase: "HEAD", WorkingTree: true}
	_, listing := Control.Files(stop, repository)
	_, changes := Control.Changes(stop, repository, comparison)
	_, counting := Control.CountLines(stop, repository, comparison)
	_, blobs := Control.ContentIDs(stop, repository, "HEAD")
	for name, err := range map[string]error{"ls-files": listing, "diff": changes, "numstat": counting, "ls-tree": blobs} {
		if !errors.Is(err, context.Canceled) {
			test.Errorf("a cancelled %s gave %v", name, err)
		}
	}
}

// How long the fake git sleeps, and how soon a cancelled one must have stopped.
const (
	fakeGitSeconds = 30
	stoppedWithin  = 5 * time.Second
	cancelAfter    = 100 * time.Millisecond
)

// sleepingGit puts first on the PATH a git that only sleeps, like a huge repository's search.
func sleepingGit(test *testing.T) {
	folder := test.TempDir()
	script := fmt.Sprintf("#!/bin/sh\nexec sleep %d\n", fakeGitSeconds)
	if err := os.WriteFile(filepath.Join(folder, "git"), []byte(script), 0o755); err != nil {
		test.Fatal(err)
	}
	test.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestASearchCancelledWhileItRunsStopsItsGit(test *testing.T) {
	if runtime.GOOS == "windows" {
		test.Skip("the fake git is a shell script")
	}
	sleepingGit(test)
	stop, cancel := context.WithCancel(context.Background())
	time.AfterFunc(cancelAfter, cancel)
	started := time.Now()
	_, err := Control.Search(stop, test.TempDir(), "lamp", versioncontrol.SearchOptions{})
	if !errors.Is(err, context.Canceled) {
		test.Errorf("a search cancelled while it ran gave %v", err)
	}
	if took := time.Since(started); took > stoppedWithin {
		test.Errorf("a search cancelled after %v gave back after %v; its git kept running", cancelAfter, took)
	}
}

// The sidebar must not show a folder that is gone.
func TestAFileDeletedButNotCommittedIsNotListed(test *testing.T) {
	repository := gitRepository(test)
	if err := os.WriteFile(filepath.Join(repository, "beam.txt"), []byte("new\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	if err := os.Remove(filepath.Join(repository, "lamp.txt")); err != nil {
		test.Fatal(err)
	}
	files, err := Control.Files(context.Background(), repository)
	if err != nil {
		test.Fatal(err)
	}
	if fmt.Sprint(files) != "[beam.txt]" {
		test.Errorf("the working tree lists %v, want only beam.txt", files)
	}
}

// A reading after a touch rewrites the index once, and the stamp tells it from a write outside.
func TestTheStateStampChangesOnlyWhenTheIndexIsWritten(test *testing.T) {
	repository := gitRepository(test)
	folders := Control.StateFolders(repository)
	before, _ := Control.StateStamp(folders)
	if before == "" {
		test.Fatal("a repository with a commit has no state stamp")
	}
	anHourAgo := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(repository, "lamp.txt"), anHourAgo, anHourAgo); err != nil {
		test.Fatal(err)
	}
	comparison := versioncontrol.Comparison{MergeBase: "HEAD", WorkingTree: true}
	read := func() string {
		if _, err := Control.Changes(context.Background(), repository, comparison); err != nil {
			test.Fatal(err)
		}
		stamp, _ := Control.StateStamp(folders)
		return stamp
	}
	afterTouch := read()
	if afterTouch == before {
		test.Error("reading a touched file did not rewrite the index, or the stamp did not tell")
	}
	if again := read(); again != afterTouch {
		test.Errorf("a second reading changed the stamp from %q to %q", afterTouch, again)
	}
	if folders := Control.StateFolders(test.TempDir()); folders != nil {
		test.Errorf("a folder that is no repository has the state folders %v", folders)
	}
}
