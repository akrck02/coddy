package declarations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// lamps reads .lamp files, which declare a lamp when they start with "lamp".
type lamps struct{ read *int }

func (lamps) Reads(path string) bool { return strings.HasSuffix(path, ".lamp") }
func (reader lamps) Declared(path string, head []byte) (tree.Declaration, bool) {
	*reader.read++
	if !strings.HasPrefix(string(head), "lamp") {
		return tree.Declaration{}, false
	}
	return tree.Declaration{Letter: "L"}, true
}

// harbour is a workspace of one project holding a lamp, a plain file and a .lamp file that is not one.
func harbour(test *testing.T) *workspace.Workspace {
	folder := test.TempDir()
	for name, content := range map[string]string{"Beacon.lamp": "lamp beacon", "Quay.lamp": "a quay", "notes.txt": "lamp"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o644); err != nil {
			test.Fatal(err)
		}
	}
	opened := workspace.New("", true)
	opened.Projects = []*project.Project{{Name: "harbour", Path: folder}}
	return &opened
}

func TestAFileIsReadOnceAndWhatItDeclaresKept(test *testing.T) {
	read := 0
	reader := New(lamps{&read}, harbour(test), work.New(true, func() {}))
	beacon := workspace.FileReference{Path: "Beacon.lamp"}
	for range 2 {
		if declared, found := reader.Declaration(beacon); !found || declared.Letter != "L" {
			test.Fatalf("the beacon declares %+v (%t), want a lamp", declared, found)
		}
	}
	if read != 1 {
		test.Errorf("the beacon was read %d times, want once", read)
	}
	if _, found := reader.Declaration(workspace.FileReference{Path: "Quay.lamp"}); found {
		test.Error("a .lamp file that declares nothing declares something")
	}
	if _, found := reader.Declaration(workspace.FileReference{Path: "notes.txt"}); found || read != 2 {
		test.Errorf("a file the reader does not read was read: %d reads", read)
	}
}

func TestOffAQueueThatWaitsAFileIsReadWhenTheWantedAreRead(test *testing.T) {
	read := 0
	woken := make(chan struct{}, 1)
	queue := work.New(false, func() { woken <- struct{}{} })
	reader := New(lamps{&read}, harbour(test), queue)
	beacon := workspace.FileReference{Path: "Beacon.lamp"}
	if _, found := reader.Declaration(beacon); found || !reader.ReadingDeclarations() {
		test.Fatal("a file not read yet is known, or not waited for")
	}
	reader.ReadWanted()
	<-woken
	queue.Take()
	if declared, found := reader.Declaration(beacon); !found || declared.Letter != "L" || reader.ReadingDeclarations() {
		test.Errorf("once read the beacon declares %+v (%t), still reading: %t", declared, found, reader.ReadingDeclarations())
	}
}

// A project read again may hold other files, or the same ones changed: what they declare is read again.
func TestWhatAFileDeclaresIsReadAgainOnlyOnceItsProjectIsReadAgain(test *testing.T) {
	read := 0
	opened := harbour(test)
	reader := New(lamps{&read}, opened, work.New(true, func() {}))
	beacon := workspace.FileReference{Path: "Beacon.lamp"}
	reader.Declaration(beacon)
	reader.Declaration(beacon)
	opened.Loaded(&project.Project{Name: "harbour", Path: opened.Projects[0].Path})
	if _, found := reader.Declaration(beacon); !found || read != 2 {
		test.Errorf("the beacon was read %d times, want once before its project was read again and once after", read)
	}
}
