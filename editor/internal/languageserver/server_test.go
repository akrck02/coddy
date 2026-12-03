package languageserver

// officialServers are the servers of Coddy's official plugins, as their plugin.json declares them.
var officialServers = []Server{
	{Name: "gopls", Command: "gopls", Languages: []string{"go"}, RootMarkers: []string{"go.mod"},
		Install: "go install golang.org/x/tools/gopls@latest", InstallEnvironment: []string{"GOTOOLCHAIN=auto"}},
	{Name: "jdtls", Command: "jdtls", Languages: []string{"java"}, OnePerWindow: true, DataFlag: "-data", FoldersInOptions: true,
		Arguments: []string{"--jvm-arg=-Djava.import.generatesMetadataFilesAtProjectRoot=false"},
		Install:   "brew install jdtls", StatusMethod: "language/status", Ready: Readiness{Status: "ServiceReady"}, ReadsAll: true,
		Options: map[string]any{"extendedClientCapabilities": map[string]any{"classFileContentsSupport": true}},
		Settings: map[string]any{"java": map[string]any{
			"import":        map[string]any{"generatesMetadataFilesAtProjectRoot": false},
			"autobuild":     map[string]any{"enabled": false},
			"configuration": map[string]any{"updateBuildConfiguration": "disabled"},
		}},
		Memory: Memory{Most: "2g", Flag: "--jvm-arg=-Xmx"}, Import: Import{OwnHome: true}},
	{Name: "kotlin-lsp", Command: "kotlin-lsp", Arguments: []string{"--stdio"}, DataFlag: "--system-path",
		Languages: []string{"kotlin"}, OnePerWindow: true, Install: "brew install JetBrains/utils/kotlin-lsp",
		Index: Index{Folder: "indexes", Keep: 1, Option: "indexDir", Retired: []string{"rocks"}, NeedsFreeGigabytes: 10}, ReadsAll: true,
		Import: Import{Models: &ModelExport{Command: "exportWorkspace", File: "workspace.json", Option: "buildTools", Tool: "json"}, OwnHome: true, After: []string{"jdtls"},
			Log: ImportLog{Method: "intellij/importLog", Prefix: "Importing with Gradle: "}}, Ready: Readiness{AfterWork: true},
		Memory: Memory{Most: "2g", Variable: "IJ_JAVA_OPTIONS"}},
}
