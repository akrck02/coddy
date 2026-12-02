package fleet

import (
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/work"
)

func TestAServerIsSummedUpInAFewWords(test *testing.T) {
	started := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	projects := []languageserver.ProjectProgress{{Path: "/a", State: "read"}, {Path: "/b", State: "reading"}, {Path: "/c", State: "reading"}}
	cases := []struct {
		progress languageserver.Progress
		headline string
		fraction float32
	}{
		{languageserver.Progress{Phase: "importing", Percent: -1, Done: 7, Total: 28, Started: started}, "Importing · 7 of 28 projects", 0.25},
		{languageserver.Progress{Phase: "indexing", Percent: 71, Started: started, Projects: projects}, "Indexing · 71 % · 1 of 3 projects", 0.71},
		{languageserver.Progress{Phase: "ready"}, "Ready", 1},
	}
	for _, each := range cases {
		view := ViewOf(each.progress)
		if view.Headline != each.headline || view.Fraction != each.fraction {
			test.Errorf("%+v is shown as %q at %v, want %q at %v", each.progress, view.Headline, view.Fraction, each.headline, each.fraction)
		}
	}
}

func TestTheStatusSaysWhatAServerDoes(test *testing.T) {
	started := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		progress languageserver.Progress
		want     string
	}{
		{languageserver.Progress{Phase: "importing", Detail: "harbour.api", Percent: -1, Done: 7, Total: 22, Started: started},
			"kotlin-lsp · importing harbour.api (7 of 22) · 3:12"},
		{languageserver.Progress{Phase: "indexing", Detail: "45%", Percent: 45, Started: started}, "kotlin-lsp · indexing 45 % · 3:12"},
		{languageserver.Progress{Phase: "starting", Detail: "Importing Gradle project(s)", Percent: -1, Started: started},
			"kotlin-lsp · starting Importing Gradle project(s) · 3:12"},
		{languageserver.Progress{Phase: "ready"}, "kotlin-lsp ready"},
	}
	for _, each := range cases {
		if said := StatusOf("kotlin-lsp", each.progress, started.Add(3*time.Minute+12*time.Second)); said != each.want {
			test.Errorf("the status says %q, want %q", said, each.want)
		}
	}
}

// The views follow the projects open: one opened that the server cannot import shows as left out
// at once, though nothing of the server changed.
func TestAProjectOpenedThatAServerCannotImportShowsLeftOutAtOnce(test *testing.T) {
	models := quiet()
	fleet := New(Settings{}, models, work.New(true, func() {}), func() {})
	server := languageserver.Server{Name: "lampls", Languages: []string{"go"}, Import: languageserver.Import{OwnHome: true}}
	fleet.at("lampls").client = &languageserver.Client{Server: server}
	fleet.Imports.reasons["/harbour"] = "its build needs a newer tool"
	if views := fleet.Views(); len(views) != 1 || len(views[0].LeftOut) != 0 {
		test.Fatalf("with no project open the views are %+v, want one server leaving none out", views)
	}
	models.Workspace.Projects = append(models.Workspace.Projects, &project.Project{Path: "/harbour", Files: []string{"quay.go"}})
	if views := fleet.Views(); len(views) != 1 || len(views[0].LeftOut) != 1 || views[0].LeftOut[0].Name != "harbour" {
		test.Errorf("once harbour is open the views are %+v, want lampls leaving harbour out", views)
	}
}
