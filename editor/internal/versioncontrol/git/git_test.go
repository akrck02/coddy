package git

import (
	"errors"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"testing"
)

func TestOnlyReadOnlyCommandsRun(test *testing.T) {
	for _, command := range []string{"commit", "push", "fetch", "checkout", "reset", "add", "update-index", "gc", "status"} {
		if _, err := run(".", command); !errors.Is(err, CommandNotReadOnly) {
			test.Errorf("git %s was allowed to run", command)
		}
	}
}

func TestNameStatusReadsRenamesAndDeletions(test *testing.T) {
	changes := parseNameStatus([]string{"M", "a.go", "R087", "old/b.go", "new/b.go", "D", "c.go", "A", "d.go"})
	if len(changes) != 4 {
		test.Fatalf("read %d changes, want 4", len(changes))
	}
	rename := changes[1]
	if rename.Status != versioncontrol.Renamed || rename.OldPath != "old/b.go" || rename.Path != "new/b.go" {
		test.Errorf("rename read as %+v", rename)
	}
	if changes[2].Status != versioncontrol.Deleted || changes[3].Status != versioncontrol.Added {
		test.Errorf("statuses read as %v and %v", changes[2].Status, changes[3].Status)
	}
}

func TestNumStatReadsRenamesAndBinaries(test *testing.T) {
	counts := parseNumStat([]string{"3\t1\ta.go", "0\t0\t", "old/b.go", "new/b.go", "-\t-\tlogo.png"})
	if counts["a.go"] != (versioncontrol.LineCounts{Added: 3, Removed: 1}) {
		test.Errorf("a.go counted as %+v", counts["a.go"])
	}
	if _, found := counts["new/b.go"]; !found {
		test.Errorf("the rename is not counted by its new path: %+v", counts)
	}
	if !counts["logo.png"].Binary {
		test.Errorf("the picture is not marked binary")
	}
}

func TestGrepOutputIsReadIntoHits(test *testing.T) {
	hits := parseGrep([]byte("HEAD:src/a.go\x0012\x005\x00\treturn lamp\nnotes.txt\x003\x001\x00lamp: on\n"), true)
	if len(hits) != 2 {
		test.Fatalf("read %d hits, want 2", len(hits))
	}
	if hits[0] != (versioncontrol.Hit{Path: "src/a.go", Line: 12, Column: 4, Text: "\treturn lamp"}) {
		test.Errorf("read %+v", hits[0])
	}
}
