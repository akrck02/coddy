package sidebar

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/project"
)

func TestTheBadgeCountsTheFilesOfEachServer(test *testing.T) {
	written := &project.Project{ServerFiles: []project.ServerFile{
		{Path: ".classpath", Server: "jdtls"}, {Path: ".project", Server: "jdtls"}, {Path: "go.work", Server: "gopls"},
	}}
	if badge := serverBadge(written); badge != "gopls · 1  jdtls · 2" {
		test.Errorf("the badge says %q", badge)
	}
	if badge := serverBadge(&project.Project{}); badge != "" {
		test.Errorf("a written no server wrote in has the badge %q", badge)
	}
}

func TestAClickOnTheBadgeIsOnlyOnIt(test *testing.T) {
	sidebar := New(testModels(nil), nil)
	sidebar.Rows = []Row{{Kind: ProjectRow}, {Kind: FileRow}}
	sidebar.marks = rowMarks{{0, serverBadgeMark}: {200, 260}}
	if !sidebar.marks.on(sidebar.Rows, 0, serverBadgeMark, 230) || sidebar.marks.on(sidebar.Rows, 0, serverBadgeMark, 190) || sidebar.marks.on(sidebar.Rows, 1, serverBadgeMark, 230) {
		test.Error("a click lands on the badge outside it, or misses it inside it")
	}
}

func TestThePointerOnTheMarkOfAProjectLeftOutFindsIt(test *testing.T) {
	sidebar := New(testModels(nil), nil)
	sidebar.Rows = []Row{{Kind: ProjectRow, Project: 3}, {Kind: FileRow}}
	sidebar.marks = rowMarks{{0, leftOutMark}: {200, 219}}
	if !sidebar.marks.on(sidebar.Rows, 0, leftOutMark, 210) || sidebar.marks.on(sidebar.Rows, 0, leftOutMark, 230) || sidebar.marks.on(sidebar.Rows, 1, leftOutMark, 210) {
		test.Error("the pointer lands on the mark outside it, or misses it inside it")
	}
}
