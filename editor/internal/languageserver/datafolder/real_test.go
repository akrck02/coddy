package datafolder

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/language/jvm"
	"github.com/akrck02/coddy/editor/internal/language/jvm/gradle"
	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// modelsKeptWait is how long the first start may take to import and settle: with every test
// running at once, the import alone may take two minutes.
const modelsKeptWait = 5 * time.Minute

func TestKotlinLspReadsAProjectFromItsModelTheSecondTime(test *testing.T) {
	server := kotlinServer()
	if _, err := exec.LookPath(server.Command); err != nil {
		test.Skipf("kotlin-lsp is not installed (%s)", server.Install)
	}
	folder := test.TempDir()
	write(test, folder, map[string]string{
		"settings.gradle.kts":              "rootProject.name = \"lamp\"\n",
		"build.gradle.kts":                 "plugins { kotlin(\"jvm\") version \"2.1.0\" }\n\nrepositories { mavenCentral() }\n",
		"src/main/kotlin/lamp/Lamp.kt":     "package lamp\n\nobject Lamp {\n    fun beam() = 2\n}\n",
		"src/main/kotlin/keeper/Keeper.kt": "package keeper\n\nimport lamp.Lamp\n\nclass Keeper {\n    val light = Lamp.beam()\n}\n",
	})
	data := test.TempDir()
	first, models := startedAndFollowing(test, server, folder, data)
	for deadline := time.Now().Add(modelsKeptWait); time.Now().Before(deadline) && !first.Settled(time.Now()); time.Sleep(time.Second) {
	}
	err := KeepModels(first, jvm.KotlinModels, models) // as the fleet does once the import has settled
	first.Stop()
	if err != nil || len(models.ToImport) != 1 || len(models.StandIns) != 0 {
		test.Fatalf("first start: %d from a model, %d imported, kept: %v", len(models.StandIns), len(models.ToImport), err)
	}
	daemons, _ := filepath.Glob(filepath.Join(data, "gradle", "daemon", "*", "daemon-*.out.log"))
	second, models := startedAndFollowing(test, server, folder, data)
	defer second.Stop()
	if len(models.StandIns) != 1 || len(models.ToImport) != 0 {
		test.Errorf("second start: %d from a model, %d imported", len(models.StandIns), len(models.ToImport))
	}
	if again, _ := filepath.Glob(filepath.Join(data, "gradle", "daemon", "*", "daemon-*.out.log")); len(again) != len(daemons) {
		test.Errorf("reading from the model ran %d Gradle daemons", len(again)-len(daemons))
	}
}

// startedAndFollowing starts a server as the fleet does, with its index and its kept models, and
// checks it follows Keeper's use of beam to Lamp.kt.
func startedAndFollowing(test *testing.T, server languageserver.Server, folder, data string) (*languageserver.Client, Models) {
	requestContext, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	models := ChooseModels(data, server, gradle.Help, []string{folder})
	launch := languageserver.Launch{Folders: []string{folder}, DataFolder: data, StandIns: models.StandIns, Home: gradle.Help,
		IndexFolder: IndexFolder(data, server, []string{folder})}
	client, err := languageserver.Start(requestContext, server, launch)
	if err != nil {
		test.Fatal(err)
	}
	use := filepath.Join(folder, "src", "main", "kotlin", "keeper", "Keeper.kt")
	content, _ := os.ReadFile(use)
	client.Tell(use, string(content), 1)
	declared, err := client.Definition(requestContext, use, languageserver.Position{Line: 5, Character: 21})
	if err != nil || len(declared) == 0 || filepath.Base(languageserver.PathOf(declared[0].URI)) != "Lamp.kt" {
		test.Errorf("beam is declared at %+v (%v), want Lamp.kt", declared, err)
	}
	return client, models
}
