package languageserver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/language/jvm/gradle"
)

// write puts files in a folder, making their parent folders.
func write(test *testing.T, folder string, files map[string]string) {
	for name, content := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			test.Fatal(err)
		}
	}
}

// A project with no model, or an outdated one, is imported instead.
func TestAProjectIsReadFromItsModelWhileItsBuildIsUnchanged(test *testing.T) {
	data, lamp, keeper := test.TempDir(), test.TempDir(), test.TempDir()
	write(test, lamp, map[string]string{"build.gradle.kts": "plugins {}\n"})
	write(test, keeper, map[string]string{"build.gradle.kts": "plugins {}\n"})
	server, _ := serverNamed("kotlin-lsp")
	keeping := keptModels{data: data, file: server.Import.Models.File}
	if err := keeping.keep(lamp, gradle.Fingerprint(lamp), map[string]any{"modules": []any{}}); err != nil {
		test.Fatal(err)
	}
	client := newClient(server, "", []string{lamp, keeper}, data, nil)
	if client.models.folderOf(lamp) != modelFolder(data, lamp) || client.models.folderOf(keeper) != keeper {
		test.Fatalf("lamp is given as %s, keeper as %s", client.models.folderOf(lamp), client.models.folderOf(keeper))
	}
	if _, err := os.Stat(filepath.Join(client.models.folderOf(lamp), server.Import.Models.File)); err != nil {
		test.Error("lamp's stand-in holds no model")
	}
	options := client.initializationOptions([]string{lamp, keeper})
	if options[server.Index.Option] != indexFolder(data, server, []string{lamp, keeper}) {
		test.Error("the index is not the projects' own: a project read from its model made another")
	}
	tools, _ := options[server.Import.Models.Option].(map[string]string)
	if len(tools) != 1 || tools[FileURI(modelFolder(data, lamp))] != server.Import.Models.Tool {
		test.Errorf("the server is told to read %v", options[server.Import.Models.Option])
	}
	if client.models.toImport[keeper] == "" || client.models.toImport[lamp] != "" {
		test.Errorf("to import: %v", client.models.toImport)
	}
	write(test, lamp, map[string]string{"build.gradle.kts": "plugins { kotlin(\"jvm\") }\n"})
	again := newClient(server, "", []string{lamp}, data, nil)
	if again.models.folderOf(lamp) != lamp {
		test.Error("a project whose build changed is still read from its old model")
	}
}

func TestAProjectReadFromItsModelCountsAsDone(test *testing.T) {
	client := newClient(Server{Import: Import{Log: fakeImportLog}}, "", nil, "", nil)
	client.folderSet.change("/lamp", true)
	client.folderSet.change("/keeper", true)
	client.models.standIns = map[string]string{"/lamp": "/data/models/1"}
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
	client := newClient(Server{Import: Import{Log: ImportLog{Method: "intellij/importLog"}}}, "", nil, "", nil)
	client.folderSet.change("/lamp", true)
	client.noteImport([]byte(`{"message": "/lamp"}`))
	if len(client.imported) != 0 || len(client.log) != 1 {
		test.Errorf("imported %v and logged %v, want no project and the message logged", client.imported, client.log)
	}
}
