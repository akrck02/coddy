package document

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
)

func TestEachErrorCarriesItsCode(test *testing.T) {
	owner := &project.Project{Path: test.TempDir()}
	os.WriteFile(filepath.Join(owner.Path, "file"), []byte("on disk"), 0o644)
	_, changed := Save(owner, "file", "mine", Stamp{})
	_, outside := Save(owner, "../escape", "mine", Stamp{})
	locked := filepath.Join(owner.Path, "locked")
	if err := os.Mkdir(locked, 0o555); err != nil {
		test.Fatal(err)
	}
	test.Cleanup(func() { os.Chmod(locked, 0o755) }) // lets the test's folder be removed
	_, notSaved := Save(owner, "locked/file", "mine", Stamp{})
	large := &project.Project{Path: test.TempDir()}
	os.WriteFile(filepath.Join(large.Path, "large"), bytes.Repeat([]byte("a"), largestShown+1), 0o644)
	tooLarge := Open(large, "large", true).Error
	os.Symlink(filepath.Join(owner.Path, "gone"), filepath.Join(owner.Path, "dangling")) // its error is checked below
	_, dangling := Save(owner, "dangling", "mine", Stamp{})
	cases := []struct {
		name string
		err  error
		code error
	}{
		{"a file changed since it was read", changed, ChangedOnDisk},
		{"a path out of the project", outside, OutsideTheProject},
		{"a file in a folder that cannot be written", notSaved, NotSaved},
		{"a file too large to show", tooLarge, TooLarge},
		{"a link to nothing", dangling, DanglingLink},
	}
	for _, kind := range cases {
		if !errors.Is(kind.err, kind.code) {
			test.Errorf("%s gave %v, want the code %v", kind.name, kind.err, kind.code)
		}
	}
}
