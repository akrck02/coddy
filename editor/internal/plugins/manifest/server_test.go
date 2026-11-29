package manifest

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// officialFolder holds Coddy's own plugins.
var officialFolder = filepath.Join("..", "..", "..", "..", "plugins")

func TestTheOfficialLanguagePluginsRunTheirServersAsCoddyDidBefore(test *testing.T) {
	want := map[string]languageserver.Server{
		"go": {Name: "gopls", Command: "gopls", Arguments: []string{}, Languages: []string{"go"}, RootMarkers: []string{"go.mod"},
			Install: "go install golang.org/x/tools/gopls@latest", InstallEnvironment: []string{"GOTOOLCHAIN=auto"}},
		"java": {Name: "jdtls", Command: "jdtls", Languages: []string{"java"}, OnePerWindow: true, DataFlag: "-data", FoldersInOptions: true,
			Arguments: []string{"--jvm-arg=-Djava.import.generatesMetadataFilesAtProjectRoot=false"},
			Install:   "brew install jdtls", StatusMethod: "language/status", Ready: languageserver.Readiness{Status: "ServiceReady"}, ReadsAll: true,
			Options: map[string]any{"extendedClientCapabilities": map[string]any{"classFileContentsSupport": true}},
			Settings: map[string]any{"java": map[string]any{
				"import":        map[string]any{"generatesMetadataFilesAtProjectRoot": false},
				"autobuild":     map[string]any{"enabled": false},
				"configuration": map[string]any{"updateBuildConfiguration": "disabled"},
			}},
			Memory: languageserver.Memory{Most: "2g", Flag: "--jvm-arg=-Xmx"}, Import: languageserver.Import{OwnHome: true}},
		"kotlin": {Name: "kotlin-lsp", Command: "kotlin-lsp", Arguments: []string{"--stdio"}, DataFlag: "--system-path",
			Languages: []string{"kotlin"}, OnePerWindow: true, Install: "brew install JetBrains/utils/kotlin-lsp",
			Index: languageserver.Index{Folder: "indexes", Keep: 1, Option: "indexDir", Retired: []string{"rocks"}, NeedsFreeGigabytes: 10}, ReadsAll: true,
			Import: languageserver.Import{Models: &languageserver.ModelExport{Command: "exportWorkspace", File: "workspace.json", Option: "buildTools", Tool: "json"}, OwnHome: true, After: []string{"jdtls"},
				Log: languageserver.ImportLog{Method: "intellij/importLog", Prefix: "Importing with Gradle: "}}, Ready: languageserver.Readiness{AfterWork: true},
			Memory: languageserver.Memory{Most: "2g", Variable: "IJ_JAVA_OPTIONS"}},
	}
	for name, server := range want {
		declared, err := Read(filepath.Join(officialFolder, name))
		if err != nil {
			test.Fatal(err)
		}
		if got, found := declared.Server(); !found || !reflect.DeepEqual(got, server) {
			test.Errorf("%s runs %+v\nwant %+v", name, got, server)
		}
	}
}
