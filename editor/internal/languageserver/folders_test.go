package languageserver

import "testing"

// A server given stand-ins in place of projects is told to read each with the build tool of its
// models, and keeps its index where it is told.
func TestAServerGivenStandInsReadsThemWithTheBuildToolOfItsModels(test *testing.T) {
	server := Server{Index: Index{Option: "indexDir"}, Import: Import{Models: &ModelExport{Option: "buildTools", Tool: "json"}}}
	client := newClient(server, Launch{IndexFolder: "/data/indexes/1", StandIns: map[string]string{"/code/lamp": "/data/models/1"}})
	options := client.initializationOptions([]string{"/code/lamp", "/code/keeper"})
	if options["indexDir"] != "/data/indexes/1" {
		test.Errorf("the server is told to keep its index at %v", options["indexDir"])
	}
	tools, _ := options["buildTools"].(map[string]string)
	if len(tools) != 1 || tools[FileURI("/data/models/1")] != "json" {
		test.Errorf("the server is told to read %v", options["buildTools"])
	}
	if client.standIns.folderOf("/code/lamp") != "/data/models/1" || client.standIns.folderOf("/code/keeper") != "/code/keeper" {
		test.Error("a project is given as the wrong folder")
	}
}

func TestAProjectReadFromItsModelCountsAsDone(test *testing.T) {
	client := newClient(Server{Import: Import{Log: fakeImportLog}}, Launch{StandIns: map[string]string{"/lamp": "/data/models/1"}})
	client.report.noteFolder("/lamp", true)
	client.report.noteFolder("/keeper", true)
	client.noteImport([]byte(`{"message": "Importing with Gradle: /keeper"}`))
	if progress := client.Progress(); progress.Done != 2 || progress.Total != 2 {
		test.Errorf("done %d of %d", progress.Done, progress.Total)
	}
	client.noteImport([]byte(`{"message": "Importing with Gradle: /data/models/1"}`))
	if _, found := client.imported["/lamp"]; !found {
		test.Error("a stand-in imported is not counted as its project")
	}
}

func TestAnImportLogWithoutAPrefixNamesNoProject(test *testing.T) {
	client := newClient(Server{Import: Import{Log: ImportLog{Method: "intellij/importLog"}}}, Launch{})
	client.report.noteFolder("/lamp", true)
	client.noteImport([]byte(`{"message": "/lamp"}`))
	if len(client.imported) != 0 || len(client.log) != 1 {
		test.Errorf("imported %v and logged %v, want no project and the message logged", client.imported, client.log)
	}
}
