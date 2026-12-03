package document

import (
	"context"
	"os"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
)

// Skipped unless REVIEW_REPOSITORY names a repository.
func TestARealRepositoryIsReadWithItsChanges(test *testing.T) {
	path := os.Getenv("REVIEW_REPOSITORY")
	if path == "" {
		test.Skip("set REVIEW_REPOSITORY to a repository to read")
	}
	project := project.Load(context.Background(), path, project.LoadOptions{WorkingTree: true, Control: git.Control})
	test.Logf("%s on %s against %s (%s), %d commits ahead, %d changed of %d files, error %q",
		project.Name, project.Branch, project.Base, project.MergeBase, project.Ahead,
		len(project.Changes), len(project.Files), project.Error)
	for index, change := range project.Changes {
		if index >= 6 {
			break
		}
		document := Open(project, change.Path, true)
		test.Logf("  %s %s (%s), %d diff lines, error %q", change.Status.Letter(), change.Path,
			document.Language, len(document.Diff), document.Error)
	}
}

func TestLatinOneTextIsRead(test *testing.T) {
	if text := asText([]byte{'c', 0xe1, 'f'}); text != "cáf" {
		test.Errorf("read %q", text)
	}
}
