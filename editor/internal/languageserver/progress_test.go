package languageserver

import (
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
