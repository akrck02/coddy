package languageserver

import (
	"strings"
	"testing"
	"time"
)

func TestAServerIsDoneImportingOnceReadyAndQuietAWhile(test *testing.T) {
	now := time.Now()
	report := &report{}
	report.start(nil, 0)
	if report.Settled(now) {
		test.Error("a server not ready yet is done importing")
	}
	close(report.ready)
	report.readyAt = now.Add(-time.Second)
	if report.Settled(now) {
		test.Error("a server ready a second ago is done importing: it may report work again")
	}
	report.readyAt = now.Add(-time.Minute)
	report.working["import"] = &work{title: "Importing"}
	if report.Settled(now) {
		test.Error("a server still importing is done importing")
	}
	delete(report.working, "import")
	report.idleAt = now.Add(-5 * time.Second)
	if report.Settled(now) {
		test.Error("a server whose import ended 5 seconds ago is done importing")
	}
	report.idleAt = now.Add(-time.Minute)
	if !report.Settled(now) {
		test.Error("a server ready and quiet for a minute is not done importing")
	}
	report.imported["lamp"] = now.Add(-3 * time.Second)
	if report.Settled(now) {
		test.Error("a server that began importing a project 3 seconds ago is done importing")
	}
}

func TestAServerReadyAfterWorkIsReadyOnceItsFirstWorkEnds(test *testing.T) {
	client := newClient(Server{Ready: Readiness{AfterWork: true}}, Launch{})
	client.noteProgress([]byte(`{"token":"import","value":{"kind":"begin","title":"Importing"}}`))
	if client.isReady() {
		test.Error("a server is ready while its first work runs")
	}
	client.noteProgress([]byte(`{"token":"import","value":{"kind":"end"}}`))
	if !client.isReady() {
		test.Error("a server is not ready once its first work ended")
	}
}

func TestAPercentageIsReadFromWordsOnlyWhenItStandsAlone(test *testing.T) {
	cases := []struct {
		words   string
		percent int
		found   bool
	}{
		{"45%", 45, true},
		{"45 % done", 45, true},
		{"45%done", 0, false},
		{"150%", 0, false},
		{"-5%", 0, false},
		{"no number here", 0, false},
	}
	for _, each := range cases {
		if percent, found := percentIn(each.words); found != each.found || found && percent != each.percent {
			test.Errorf("%q reads as %d (%t), want %d (%t)", each.words, percent, found, each.percent, each.found)
		}
	}
}

func TestAPieceOfWorkIsNamedByWhatItsTitleSays(test *testing.T) {
	for title, phase := range map[string]string{"Importing Gradle project": "importing", "Indexing": "indexing", "": "working", "Compiling": "compiling"} {
		if got := phaseOf(title); got != phase {
			test.Errorf("work titled %q is in phase %q, want %q", title, got, phase)
		}
	}
}

func TestAReportWithoutWordsKeepsTheWorkSaidBeforeAndReadsItsPercentage(test *testing.T) {
	client := newClient(Server{Ready: Readiness{AfterWork: true}}, Launch{})
	client.noteProgress([]byte(`{"token":"read","value":{"kind":"begin","title":"Reading","message":"lamp.go"}}`))
	client.noteProgress([]byte(`{"token":"read","value":{"kind":"report","percentage":30}}`))
	if progress := client.Progress(); progress.Detail != "lamp.go" || progress.Percent != 30 {
		test.Errorf("the work says %q at %d%%, want lamp.go at 30%%", progress.Detail, progress.Percent)
	}
	client.noteProgress([]byte(`{"token":"read","value":{"kind":"report","message":"60%"}}`))
	if progress := client.Progress(); progress.Percent != 60 {
		test.Errorf("a report saying 60%% leaves the work at %d%%", progress.Percent)
	}
}

func TestOnlyTheStatusThatMeansReadyMakesAServerReady(test *testing.T) {
	client := newClient(Server{StatusMethod: "language/status", Ready: Readiness{Status: "Started"}}, Launch{})
	client.noteStatus([]byte(`{"type":"Starting","message":"45% Starting"}`))
	if progress := client.Progress(); client.isReady() || progress.Phase != "starting" || progress.Percent != 45 || progress.Detail != "45% Starting" {
		test.Fatalf("after a Starting status the server is ready %t, %+v", client.isReady(), progress)
	}
	client.noteStatus([]byte(`{"type":"Message","message":""}`))
	if progress := client.Progress(); progress.Detail != "45% Starting" {
		test.Errorf("a status without words replaced %q with %q", "45% Starting", progress.Detail)
	}
	client.noteStatus([]byte(`{"type":"Started","message":"Ready"}`))
	if !client.isReady() {
		test.Error("the status that means ready did not make the server ready")
	}
}

func TestALoggedMessageKeepsItsFirstLineAndIsAnErrorOnlyOfTypeOne(test *testing.T) {
	client := newClient(Server{}, Launch{})
	client.noteLog([]byte(`{"type":1,"message":"Build failed\nat line 3"}`))
	client.noteLog([]byte(`{"type":3,"message":"Importing"}`))
	client.noteLog([]byte(`{"type":1,"message":"  "}`))
	log := client.Progress().Log
	if len(log) != 2 || log[0].Text != "Build failed" || !log[0].Error || log[1].Text != "Importing" || log[1].Error {
		test.Errorf("the log is %+v, want an error Build failed and a message Importing, and no blank", log)
	}
}

func TestEachProjectSaysWhetherItIsReadImportedOrWaitsItsTurn(test *testing.T) {
	report := &report{}
	report.start(nil, 0)
	report.noteFolder("/harbour", true)
	report.noteFolder("/lighthouse", true)
	states := func() string {
		var said []string
		for _, each := range report.Progress().Projects {
			said = append(said, each.State)
		}
		return strings.Join(said, " ")
	}
	if got := states(); got != "reading reading" {
		test.Errorf("before it is ready the projects are %q, want reading reading", got)
	}
	report.becomeReady()
	if got := states(); got != "read read" {
		test.Errorf("once ready and idle the projects are %q, want read read", got)
	}
	report.noteWork("import", workNote{Kind: "begin", Title: "Importing"})
	report.noteImport("/lighthouse")
	if got := states(); got != "waiting importing" {
		test.Errorf("while lighthouse imports the projects are %q, want harbour waiting, lighthouse importing", got)
	}
	if progress := report.Progress(); progress.Detail != "lighthouse" {
		test.Errorf("the import says %q, want the project it imports, lighthouse", progress.Detail)
	}
	report.noteWork("index", workNote{Kind: "begin", Title: "Indexing", Message: "jars"})
	if progress := report.Progress(); progress.Phase == "indexing" && progress.Detail != "jars" {
		test.Errorf("indexing says %q, want its own words, jars", progress.Detail)
	}
}
