package manifest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// writeManifest writes a plugin.json into a new subfolder of folder.
func writeManifest(test *testing.T, folder, name, text string) {
	test.Helper()
	pluginFolder := filepath.Join(folder, name)
	if err := os.MkdirAll(pluginFolder, 0o755); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginFolder, FileName), []byte(text), 0o644); err != nil {
		test.Fatal(err)
	}
}

func TestAPluginContributesOnlyWhatItsProtocolCarries(test *testing.T) {
	folder := test.TempDir()
	writeManifest(test, folder, "server-with-action", `{"name": "a", "command": ["a"], "speaks": "lsp",
		"contributes": {"languageServer": {"languages": ["go"]}, "actions": [{"id": "a", "title": "A"}]}}`)
	writeManifest(test, folder, "server-without-languages", `{"name": "b", "command": ["b"], "speaks": "lsp",
		"contributes": {"languageServer": {}}}`)
	writeManifest(test, folder, "coddy-with-server", `{"name": "c", "command": ["c"], "speaks": "coddy",
		"contributes": {"languageServer": {"languages": ["go"]}}}`)
	writeManifest(test, folder, "unknown-protocol", `{"name": "d", "command": ["d"], "speaks": "dap"}`)
	for _, name := range []string{"server-with-action", "server-without-languages", "coddy-with-server", "unknown-protocol"} {
		if _, err := Read(filepath.Join(folder, name)); !errors.Is(err, Invalid) {
			test.Errorf("%s was read with %v, want plugins.bad-manifest", name, err)
		}
	}
}

func TestAVersionControlNeedsAMarkerAndACommand(test *testing.T) {
	folder := test.TempDir()
	writeManifest(test, folder, "fine", `{"name": "fine", "command": ["fine"], "speaks": "coddy", "contributes": {"versionControl": {"name": "fine", "marker": ".fine"}}}`)
	writeManifest(test, folder, "unmarked", `{"name": "unmarked", "command": ["unmarked"], "speaks": "coddy", "contributes": {"versionControl": {"name": "unmarked"}}}`)
	writeManifest(test, folder, "idle", `{"name": "idle", "contributes": {"versionControl": {"name": "idle", "marker": ".idle"}}}`)
	if manifest, err := Read(filepath.Join(folder, "fine")); err != nil || manifest.Contributes.VersionControl.Marker != ".fine" {
		test.Errorf("a whole version control was read as %+v (%v)", manifest.Contributes.VersionControl, err)
	}
	for _, name := range []string{"unmarked", "idle"} {
		if _, err := Read(filepath.Join(folder, name)); !errors.Is(err, Invalid) {
			test.Errorf("%s was read with %v, want plugins.bad-manifest", name, err)
		}
	}
}

func TestAReviewSourceNeedsACommand(test *testing.T) {
	folder := test.TempDir()
	writeManifest(test, folder, "idle", `{"name": "idle", "contributes": {"reviewSource": {"name": "Idle"}}}`)
	if _, err := Read(filepath.Join(folder, "idle")); !errors.Is(err, Invalid) {
		test.Errorf("a review source without a command was read with %v", err)
	}
}
