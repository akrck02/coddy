package datafolder

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/language/jvm"
	"github.com/akrck02/coddy/editor/internal/language/jvm/gradle"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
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
	server := kotlinServer()
	if err := keepModel(data, server.Import.Models.File, lamp, gradle.Fingerprint(lamp), map[string]any{"modules": []any{}}); err != nil {
		test.Fatal(err)
	}
	models := ChooseModels(data, server, []string{lamp, keeper})
	if models.StandIns[lamp] != modelFolder(data, lamp) || models.StandIns[keeper] != "" {
		test.Fatalf("the stand-ins are %v", models.StandIns)
	}
	if _, err := os.Stat(filepath.Join(models.StandIns[lamp], server.Import.Models.File)); err != nil {
		test.Error("lamp's stand-in holds no model")
	}
	if models.ToImport[keeper] == "" || models.ToImport[lamp] != "" {
		test.Errorf("to import: %v", models.ToImport)
	}
	write(test, lamp, map[string]string{"build.gradle.kts": "plugins { kotlin(\"jvm\") }\n"})
	if again := ChooseModels(data, server, []string{lamp}); len(again.StandIns) != 0 {
		test.Error("a project whose build changed is still read from its old model")
	}
}

// kotlinServer is kotlin-lsp as its plugin.json declares it, with Gradle's help, as the fleet gives it.
func kotlinServer() languageserver.Server {
	read, err := manifest.Read("../../../../plugins/kotlin")
	if err != nil {
		panic(err) // the official plugin is part of the repository
	}
	server, _ := read.Server()
	server.Import.Help = languageserver.ImportHelp{Tool: "Gradle", Home: gradle.Help, Builds: gradle.Help, Parts: jvm.KotlinModels}
	return server
}
