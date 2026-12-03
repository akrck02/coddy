package sidebar

import (
	"fmt"
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// The workspace of the frame benchmarks: more projects than most, each with folders and files, so
// a cost that grows with the workspace shows.
const (
	manyProjects      = 200
	filesPerProject   = 30
	foldersPerProject = 5
)

// scrollRowsPerFrame is how far each frame of a scrolling benchmark moves, as a fast wheel does.
const scrollRowsPerFrame = 3

// counted lists every file, and counts on each project's row how much of it is done, as the review
// mode counts the files viewed: words and a bar of progress on every project.
type counted struct{ everyFile }

func (counted) Decorate(row Row) Decoration {
	if row.Kind != ProjectRow {
		return Decoration{}
	}
	return Decoration{Words: []Word{{Text: "1/3", Ink: QuietInk}}, Progress: &Progress{Done: 1, Total: 3}}
}

// manyProjectsOpen are manyProjects made-up projects, each of foldersPerProject folders.
func manyProjectsOpen() []*project.Project {
	projects := make([]*project.Project, manyProjects)
	for index := range projects {
		files := make([]string, filesPerProject)
		for file := range files {
			files[file] = fmt.Sprintf("folder%d/lamp%d.go", file%foldersPerProject, file)
		}
		name := fmt.Sprintf("harbour%d", index)
		projects[index] = &project.Project{Name: name, Path: "/projects/" + name, Loaded: true, Files: files}
	}
	return projects
}

// listingMany is a test window of 400 by 800 pixels showing a sidebar of many projects, every one
// open and counted, its frames building the sidebar alone.
func listingMany(test testing.TB) (*Sidebar, *uitest.Window) {
	test.Helper()
	sidebar, window := newTestSidebar(manyProjectsOpen()...)
	sidebar.SetListing(counted{})
	sidebar.listed.setAllOpen("", true)
	sidebar.Stale = true
	driven, err := uitest.New(func(context *ui.Context) { sidebar.Build(context, window) }, uitest.Size(400, 800))
	if err != nil {
		test.Fatal(err)
	}
	driven.Frames(2)
	return sidebar, driven
}

// benchmarkFrames runs a frame per iteration, moving the sidebar as move says first.
func benchmarkFrames(bench *testing.B, move func(sidebar *Sidebar)) {
	sidebar, window := listingMany(bench)
	bench.ReportAllocs()
	bench.ResetTimer()
	for range bench.N {
		move(sidebar)
		window.Frame()
	}
}

func BenchmarkAnIdleFrameOfManyProjects(bench *testing.B) {
	benchmarkFrames(bench, func(*Sidebar) {})
}

func BenchmarkScrollingManyProjects(bench *testing.B) {
	benchmarkFrames(bench, func(sidebar *Sidebar) {
		sidebar.list.Offset += scrollRowsPerFrame * RowHeight
		if sidebar.list.Offset > float32(len(sidebar.Rows))*RowHeight {
			sidebar.list.Offset = 0
		}
	})
}
