package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// A worktree's state is in two places: its own folder under the common one (HEAD, index) and the
// common folder with its refs, where a commit in the worktree moves its branch.
func TestAWorktreesStateFoldersAreItsOwnAndTheCommonOnes(test *testing.T) {
	main := gitRepository(test)
	tower := filepath.Join(test.TempDir(), "tower")
	command := exec.Command("git", "worktree", "add", "-q", "-b", "feature/tower", tower)
	command.Dir = main
	if output, err := command.CombinedOutput(); err != nil {
		test.Fatalf("git worktree add: %v %s", err, output)
	}
	common := realPath(test, filepath.Join(main, ".git"))
	folders := Control.StateFolders(tower)
	for index, folder := range folders {
		folders[index] = realPath(test, folder)
	}
	for _, wanted := range []string{filepath.Join(common, "worktrees", "tower"), common, filepath.Join(common, "refs", "heads", "feature")} {
		if !slices.Contains(folders, wanted) {
			test.Errorf("the worktree's state folders %v leave out %s", folders, wanted)
		}
	}
	if slices.Contains(folders, filepath.Join(common, "worktrees")) || slices.Contains(folders, filepath.Join(common, "objects")) {
		test.Errorf("the worktree's state folders %v hold other worktrees' or the objects", folders)
	}
}

// A lock that comes and goes, and a commit's message, change no state: the stamp stays.
func TestTheStateStampLeavesLocksAndMessagesOut(test *testing.T) {
	repository := gitRepository(test)
	folders := Control.StateFolders(repository)
	before, _ := Control.StateStamp(folders)
	for _, name := range []string{"index.lock", "COMMIT_EDITMSG"} {
		if err := os.WriteFile(filepath.Join(repository, ".git", name), []byte("x"), 0o644); err != nil {
			test.Fatal(err)
		}
	}
	if after, _ := Control.StateStamp(folders); after != before {
		test.Errorf("a lock and a message changed the stamp from %q to %q", before, after)
	}
	if err := os.WriteFile(filepath.Join(repository, ".git", "refs", "heads", "lantern"), []byte("x\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	if after, _ := Control.StateStamp(folders); after == before {
		test.Error("a new branch left the stamp as it was")
	}
}

// realPath is a path with its links followed, as a temporary folder may sit behind one.
func realPath(test *testing.T, path string) string {
	test.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		test.Fatal(err)
	}
	return real
}

// The folders git neither tracks nor ignores are listed, those inside them and empty ones too; an
// ignored one is not, nor one a .gitignore inside an untracked folder leaves out.
func TestTheUntrackedFoldersLeaveTheIgnoredOnesOut(test *testing.T) {
	repository := gitRepository(test)
	for _, folder := range []string{"drafts/deep", "out/classes", "tools/src", "tools/out/classes", "tools/node_modules/pkg"} {
		if err := os.MkdirAll(filepath.Join(repository, folder), 0o755); err != nil {
			test.Fatal(err)
		}
	}
	for path, text := range map[string]string{".gitignore": "out/\n", "tools/.gitignore": "build/\nnode_modules/\n", "tools/node_modules/pkg/index.js": "x\n"} {
		if err := os.WriteFile(filepath.Join(repository, path), []byte(text), 0o644); err != nil {
			test.Fatal(err)
		}
	}
	folders, err := Control.UntrackedFolders(context.Background(), repository)
	if want := []string{"drafts", "drafts/deep", "tools", "tools/src"}; err != nil || !slices.Equal(folders, want) {
		test.Errorf("the untracked folders are %v, %v; want %v", folders, err, want)
	}
}
