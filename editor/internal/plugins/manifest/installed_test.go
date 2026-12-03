package manifest

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

var (
	fakeServerOnce sync.Once
	fakeServerPath string
	fakeServerErr  error
)

// fakeLanguageServer is the language server of the languageserver package's tests, built once.
func fakeLanguageServer(test *testing.T) string {
	test.Helper()
	fakeServerOnce.Do(func() {
		folder, err := os.MkdirTemp("", "fakeserver")
		if err != nil {
			fakeServerErr = err
			return
		}
		fakeServerPath = filepath.Join(folder, "fakeserver")
		output, err := exec.Command("go", "build", "-o", fakeServerPath, "../../languageserver/testdata/fakeserver").CombinedOutput()
		if err != nil {
			fakeServerErr = errors.New(err.Error() + "\n" + string(output))
		}
	})
	if fakeServerErr != nil {
		test.Fatalf("building the fake server: %v", fakeServerErr)
	}
	return fakeServerPath
}

// installedServer is the language server of a plugin.json, run as the fake server with an
// environment of its own.
func installedServer(test *testing.T, manifest string, environment ...string) languageserver.Server {
	test.Helper()
	folder := test.TempDir()
	if err := os.WriteFile(filepath.Join(folder, FileName), []byte(manifest), 0o644); err != nil {
		test.Fatal(err)
	}
	read, err := Read(folder)
	if err != nil {
		test.Fatal(err)
	}
	server, found := read.Server()
	if !found {
		test.Fatal("the plugin runs no language server")
	}
	server.Command, server.Environment = fakeLanguageServer(test), environment
	return server
}

// goProject is a folder with one Go file, lamp.go, that declares Beam on its third line.
func goProject(test *testing.T) string {
	folder := test.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "lamp.go"), []byte("package lamp\n\nfunc Beam() int { return 2 }\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	return folder
}

// withinSeconds is a context that ends after some seconds, so a stuck server fails the test.
func withinSeconds(test *testing.T, seconds int) context.Context {
	requestContext, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
	test.Cleanup(cancel)
	return requestContext
}

// A plugin.json installed in Coddy's folder stays as it was written: the Java plugin's said only
// ready.status, and a server asked before it is ready answers nothing.
func TestAPluginThatDeclaresOnlyAReadyStatusWaitsForItsServerToSayIt(test *testing.T) {
	server := installedServer(test, `{"name": "lamp", "command": ["fakeserver"], "speaks": "lsp",
		"contributes": {"languageServer": {"languages": ["go"], "ready": {"status": "ServiceReady"}}}}`,
		"FAKE_LSP_READY=ServiceReady", "FAKE_LSP_BLANK=1")
	folder := goProject(test)
	client, err := languageserver.Start(withinSeconds(test, 5), server, languageserver.Launch{Root: folder})
	if err != nil {
		test.Fatal(err)
	}
	defer client.Stop()
	if client.Ready() {
		test.Error("the server is ready before it said so")
	}
	declared, err := client.Definition(withinSeconds(test, 5), filepath.Join(folder, "lamp.go"), languageserver.Position{Line: 2, Character: 6})
	if err != nil || len(declared) != 1 {
		test.Errorf("asked while it read, the server declared Beam at %+v (%v)", declared, err)
	}
}

// The Kotlin plugin's plugin.json, as installed before it declared import.log, still follows
// kotlin-lsp's import project by project.
func TestAPluginThatDeclaresNoImportLogStillCountsTheProjectsItsServerImports(test *testing.T) {
	server := installedServer(test, `{"name": "lamp", "command": ["fakeserver"], "speaks": "lsp",
		"contributes": {"languageServer": {"languages": ["go"], "ready": {"afterWork": true}}}}`,
		"FAKE_LSP_BUSY=300")
	folder := goProject(test)
	client, err := languageserver.Start(withinSeconds(test, 5), server, languageserver.Launch{Folders: []string{folder}})
	if err != nil {
		test.Fatal(err)
	}
	defer client.Stop()
	for deadline := time.Now().Add(3 * time.Second); client.Progress().Done == 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
	}
	if progress := client.Progress(); progress.Done != 1 || progress.Total != 1 {
		test.Errorf("the server imported %d of %d projects, want 1 of 1", progress.Done, progress.Total)
	}
}
