package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/versioncontrol/git"

	"github.com/akrck02/coddy/editor/internal/project"
)

// workspaceWithFile is a workspace with one project, a plain folder holding one file.
func workspaceWithFile(test *testing.T, content string) (Workspace, FileReference, string) {
	folder := test.TempDir()
	path := filepath.Join(folder, "harbour.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		test.Fatal(err)
	}
	opened := newWithGit("", true)
	opened.Projects = []*project.Project{{Name: "harbour", Path: folder}}
	return opened, FileReference{Project: 0, Path: "harbour.txt"}, path
}

func TestADocumentChangedOnDiskIsReadAgain(test *testing.T) {
	opened, reference, path := workspaceWithFile(test, "one boat\n")
	opened.Keep(ReadDocument(opened.Projects[0], reference, true))
	if _, cached := opened.Document(reference); !cached {
		test.Fatal("a document just read is not kept")
	}
	if err := os.WriteFile(path, []byte("two boats and a lighthouse\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	if _, cached := opened.Document(reference); cached {
		test.Error("a document whose file changed on disk is still given from the cache")
	}
}

func TestACacheOverItsBudgetForgetsTheLeastRecentlyUsedDocument(test *testing.T) {
	document := &document.Document{Text: "a line of text"}
	size := sizeOf(document)
	cache := newDocumentCache(2 * size)
	first, second, third := FileReference{Path: "first"}, FileReference{Path: "second"}, FileReference{Path: "third"}
	cache.keep(Read{Reference: first, Document: document})
	cache.keep(Read{Reference: second, Document: document})
	cache.take(first, diskStamp{}) // the first is now the most recently used
	cache.keep(Read{Reference: third, Document: document})
	if _, kept := cache.take(second, diskStamp{}); kept {
		test.Error("the least recently used document is kept past the budget")
	}
	for _, reference := range []FileReference{first, third} {
		if _, kept := cache.take(reference, diskStamp{}); !kept {
			test.Errorf("%s is forgotten, though it was used more recently", reference.Path)
		}
	}
	if cache.used != 2*size {
		test.Errorf("the cache counts %d bytes, want %d", cache.used, 2*size)
	}
}

func TestASmallerBudgetForgetsTheLeastRecentlyUsedDocumentsAtOnce(test *testing.T) {
	opened := newWithGit("", true)
	opened.SetDocumentMegabytes(64)
	text := strings.Repeat("a line of text that fills the cache\n", 30000) // about a megabyte
	references := []FileReference{{Path: "first"}, {Path: "second"}, {Path: "third"}}
	for _, reference := range references {
		opened.documents.keep(Read{Reference: reference, Document: &document.Document{Text: text}})
	}
	opened.documents.setBudget(2 * sizeOf(&document.Document{Text: text}))
	if documents, _ := opened.DocumentUse(); documents != 2 {
		test.Fatalf("after the budget shrank to two documents, %d are kept", documents)
	}
	if _, kept := opened.documents.take(references[0], diskStamp{}); kept {
		test.Error("the document opened longest ago is kept")
	}
}

func TestABudgetIsKeptWithinItsEndsInWholeSteps(test *testing.T) {
	cases := map[int]int{0: DefaultDocumentMegabytes, 100: 96, 8: DocumentMegabytesLeast, 4000: DocumentMegabytesMost, 128: 128}
	for asked, want := range cases {
		opened := newWithGit("", true)
		opened.SetDocumentMegabytes(asked)
		if opened.DocumentMegabytes() != want {
			test.Errorf("asking %d MB keeps %d MB, want %d", asked, opened.DocumentMegabytes(), want)
		}
	}
}

func TestAProjectReadAgainForgetsItsDocuments(test *testing.T) {
	opened, reference, _ := workspaceWithFile(test, "one boat\n")
	opened.Keep(ReadDocument(opened.Projects[0], reference, true))
	opened.Loaded(&project.Project{Name: "harbour", Path: opened.Projects[0].Path, Loaded: true})
	if !opened.Projects[0].Loaded {
		test.Error("the project read is not put in the place of the old one")
	}
	if _, cached := opened.Document(reference); cached {
		test.Error("a document read from the project before it was read again is still kept")
	}
}

func TestABaseOfOneProjectLeavesTheOthersOnTheBaseForAll(test *testing.T) {
	opened := newWithGit("origin/main", true)
	opened.SetBase("/harbour", "v1.0")
	if base := opened.BaseFor("/harbour"); base != "v1.0" {
		test.Errorf("the project with its own base is compared against %q", base)
	}
	if base := opened.BaseFor("/lighthouse"); base != "origin/main" {
		test.Errorf("another project is compared against %q, not the base for all", base)
	}
	opened.SetBaseForAll("develop")
	if base := opened.BaseFor("/harbour"); base != "develop" {
		test.Errorf("after a base for all, the project keeps its own %q", base)
	}
}

func TestAPullRequestsCommentsLastUntilItsProjectIsComparedAgain(test *testing.T) {
	opened := newWithGit("origin/main", true)
	comments := map[string]map[int]string{"tide.go": {4: "keeper: always on?"}}
	opened.SetReview("/harbour", "head", "base", comments)
	opened.SetReview("/lighthouse", "head", "base", comments)
	if said := opened.ReviewComments("/harbour", "tide.go")[4]; said != "keeper: always on?" {
		test.Fatalf("the reviewed file's line 4 says %q", said)
	}
	if head := opened.LoadOptions("/harbour").Head; head != "head" {
		test.Errorf("the reviewed project is read at %q, want the pull request's head", head)
	}
	opened.SetBase("/harbour", "v1.0")
	if opened.ReviewComments("/harbour", "tide.go") != nil || opened.LoadOptions("/harbour").Head != "" {
		test.Error("a project given a base of its own keeps the pull request's comments or head")
	}
	if opened.ReviewComments("/lighthouse", "tide.go") == nil {
		test.Error("another project's base dropped this project's pull request")
	}
	opened.SetBaseForAll("develop")
	if opened.ReviewComments("/lighthouse", "tide.go") != nil {
		test.Error("a base for all kept a pull request's comments")
	}
}

func TestWhatAFileDeclaresIsForgottenOnlyWhenItsProjectIsReadAgain(test *testing.T) {
	opened := newWithGit("origin/main", true)
	opened.Projects = []*project.Project{{Name: "harbour", Path: "/harbour"}, {Name: "lighthouse", Path: "/lighthouse"}}
	opened.KeepDeclaration("/harbour", "Tide.java", tree.Declaration{Letter: "C"})
	opened.KeepDeclaration("/lighthouse", "Lamp.java", tree.Declaration{Letter: "I"})
	opened.Loaded(&project.Project{Name: "harbour", Path: "/harbour"})
	if _, known := opened.Declared("/harbour", "Tide.java"); known {
		test.Error("a project read again keeps what its files declared")
	}
	if declared, _ := opened.Declared("/lighthouse", "Lamp.java"); declared.Letter != "I" {
		test.Errorf("another project's file declares %q after harbour was read again, want I", declared.Letter)
	}
}

// newWithGit is a workspace with nothing open that reads git repositories, as the window's does.
func newWithGit(base string, workingTree bool) Workspace {
	opened := New(base, workingTree)
	opened.Marked = []Marked{{Marker: git.Marker, Control: git.Control}}
	return opened
}

func TestAPathOnDiskIsReferredToByTheNearestProjectThatHoldsIt(test *testing.T) {
	harbour := filepath.Join(test.TempDir(), "harbour")
	projects := []*project.Project{{Path: harbour}, {Path: filepath.Join(harbour, "lighthouse")}}
	cases := []struct {
		path  string
		want  FileReference
		found bool
	}{
		{filepath.Join(harbour, "quay.go"), FileReference{Project: 0, Path: "quay.go"}, true},
		{filepath.Join(harbour, "lighthouse", "lamp", "bulb.go"), FileReference{Project: 1, Path: "lamp/bulb.go"}, true},
		{filepath.Join(harbour, "..beacon.go"), FileReference{Project: 0, Path: "..beacon.go"}, true},
		{filepath.Join(filepath.Dir(harbour), "town.go"), FileReference{}, false},
	}
	for _, each := range cases {
		reference, found := ReferenceOf(projects, each.path)
		if reference != each.want || found != each.found {
			test.Errorf("%s is %+v (%v), want %+v (%v)", each.path, reference, found, each.want, each.found)
		}
	}
}

func TestAProjectIsFoundByItsPathAmongThoseOpen(test *testing.T) {
	opened := New("", true)
	opened.Projects = []*project.Project{{Path: "/harbour"}, {Path: "/lighthouse"}}
	if index := opened.ProjectIndex("/lighthouse"); index != 1 {
		test.Errorf("lighthouse is at %d, want 1", index)
	}
	if index := opened.ProjectIndex("/quay"); index != -1 {
		test.Errorf("a path not open is at %d, want -1", index)
	}
}

func TestAProjectUnreadKeepsItsNameAndTheFolderItWasFoundIn(test *testing.T) {
	opened := New("", true)
	opened.Projects = []*project.Project{{Name: "lighthouse", Path: "/harbour/lighthouse", Root: "/harbour", Loaded: true}}
	if path := opened.Unread(0); path != "/harbour/lighthouse" {
		test.Errorf("Unread gave %q, want the project's path", path)
	}
	unread := opened.Projects[0]
	if unread.Loaded || unread.Name != "lighthouse" || unread.Root != "/harbour" {
		test.Errorf("the project unread is %+v, want lighthouse found in /harbour and not loaded", *unread)
	}
}
