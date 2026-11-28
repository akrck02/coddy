package codebase

import (
	"context"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"
	"os"
	"testing"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// TestReadingARealRepository reads a repository named by REVIEW_REPOSITORY, to try the reading
// against real developments; without it the test is skipped.
func TestARealRepositoryIsReadWithItsChanges(test *testing.T) {
	path := os.Getenv("REVIEW_REPOSITORY")
	if path == "" {
		test.Skip("set REVIEW_REPOSITORY to a repository to read")
	}
	project := LoadProject(context.Background(), path, LoadOptions{WorkingTree: true, Control: git.Control})
	test.Logf("%s on %s against %s (%s), %d commits ahead, %d changed of %d files, error %q",
		project.Name, project.Branch, project.Base, project.MergeBase, project.Ahead,
		len(project.Changes), len(project.Files), project.Error)
	for index, change := range project.Changes {
		if index >= 6 {
			break
		}
		document := OpenDocument(project, change.Path, true)
		added, removed := Counts(document.Diff)
		test.Logf("  %s %s (%s) +%d -%d, %d rows folded, error %q", change.Status.Letter(), change.Path,
			document.Language, added, removed, len(DiffRows(document.Diff, 3, nil)), document.Error)
	}
}

func unchangedLines(count int) []versioncontrol.DiffLine {
	lines := make([]versioncontrol.DiffLine, count)
	for index := range lines {
		lines[index] = versioncontrol.DiffLine{Kind: versioncontrol.Context, OldNumber: index + 1, NewNumber: index + 1}
	}
	return lines
}

func TestUnchangedLinesFarFromAChangeAreFolded(test *testing.T) {
	diff := unchangedLines(20)
	diff[10].Kind = versioncontrol.Insertion
	rows := DiffRows(diff, 3, nil)
	// 7 folded, 3 before, the change, 3 after, 6 folded
	if len(rows) != 9 || !rows[0].IsFold() || rows[0].Folded != 7 || !rows[8].IsFold() || rows[8].Folded != 6 {
		test.Fatalf("rows: %+v", rows)
	}
	opened := DiffRows(diff, 3, map[int]bool{0: true})
	if len(opened) != 15 {
		test.Errorf("opening the first fold shows %d rows, want 15", len(opened))
	}
	if all := DiffRows(diff, -1, nil); len(all) != 20 {
		test.Errorf("the full view shows %d rows, want 20", len(all))
	}
	if starts := HunkStarts(rows); len(starts) != 1 || starts[0] != 4 {
		test.Errorf("hunks start at %v, want [4]", starts)
	}
}

func TestAChainOfLoneFoldersIsOneFolder(test *testing.T) {
	tree := BuildTree([]string{"src/main/java/com/lamp/Lamp.java", "src/main/java/com/lamp/Beam.java", "README.md"},
		func(path string) bool { return path == "README.md" || path == "src/main/java/com/lamp/Beam.java" })
	if tree.Changed != 2 || len(tree.Folders) != 1 || len(tree.Files) != 1 {
		test.Fatalf("root: %+v", tree)
	}
	folder := tree.Folders[0]
	if folder.Name != "src/main/java/com/lamp" || folder.Changed != 1 || len(folder.Files) != 2 {
		test.Errorf("folder: %+v", folder)
	}
}

func TestLatinOneTextIsRead(test *testing.T) {
	if text := asText([]byte{'c', 0xe1, 'f'}); text != "cáf" {
		test.Errorf("read %q", text)
	}
}

func TestTheChangedWordsOfAReplacedLineAreFound(test *testing.T) {
	rows := []Row{
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Removal, OldNumber: 1}},
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Insertion, NewNumber: 1}},
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Removal, OldNumber: 2}},
		{Line: versioncontrol.DiffLine{Kind: versioncontrol.Insertion, NewNumber: 2}},
	}
	texts := map[versioncontrol.DiffLine]string{
		rows[0].Line: `version = "1.5.26"`, rows[1].Line: `version = "1.5.27"`,
		rows[2].Line: `alpha`, rows[3].Line: `something else entirely`,
	}
	spans := InlineChanges(rows, func(line versioncontrol.DiffLine) []rune { return []rune(texts[line]) })
	if spans[0] != (Span{16, 17}) || spans[1] != (Span{16, 17}) {
		test.Errorf("the version's changed digit is at %+v and %+v, want 16–17", spans[0], spans[1])
	}
	if _, marked := spans[3]; marked {
		test.Errorf("a line replaced wholly has a changed part marked: %+v", spans[3])
	}
}

func TestTheGutterMarksAddedChangedAndRemovedLines(test *testing.T) {
	diff := []versioncontrol.DiffLine{
		{Kind: versioncontrol.Context, OldNumber: 1, NewNumber: 1},
		{Kind: versioncontrol.Removal, OldNumber: 2},
		{Kind: versioncontrol.Insertion, NewNumber: 2},
		{Kind: versioncontrol.Insertion, NewNumber: 3},
		{Kind: versioncontrol.Context, OldNumber: 3, NewNumber: 4},
		{Kind: versioncontrol.Removal, OldNumber: 4},
		{Kind: versioncontrol.Context, OldNumber: 5, NewNumber: 5},
		{Kind: versioncontrol.Insertion, NewNumber: 6},
		{Kind: versioncontrol.Removal, OldNumber: 6},
	}
	marks := LineMarks(diff)
	want := map[int]Mark{2: ModifiedMark, 3: ModifiedMark, 5: RemovedAbove, 6: AddedMark}
	for number, mark := range want {
		if marks[number] != mark {
			test.Errorf("line %d is marked %d, want %d", number, marks[number], mark)
		}
	}
}

// In a plain folder's tree, each project inside it has a folder of its own, even one that holds
// nothing else, and no chain of lone folders swallows it.
func TestAPlainFoldersTreeHasAPlaceForEachProjectInside(test *testing.T) {
	tree := BuildTreeAround([]string{"guide.pdf"}, []string{"archive/projects/harbour"}, nil)
	if len(tree.Folders) != 1 {
		test.Fatalf("the top holds %d folders, want 1", len(tree.Folders))
	}
	chain := tree.Folders[0]
	if chain.Name != "archive/projects" || len(chain.Folders) != 1 {
		test.Fatalf("the top's folder is %q with %d folders, want archive/projects with 1", chain.Name, len(chain.Folders))
	}
	if place := chain.Folders[0]; !place.IsProject || place.Path != "archive/projects/harbour" || place.Name != "harbour" {
		test.Errorf("the place is %+v, want harbour, the place of a project", place)
	}
}
