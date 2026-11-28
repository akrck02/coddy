package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// moduleRoot is the folder of go.mod, seen from this package's folder.
const moduleRoot = "../.."

// goSources gives each Go file of the module that is not a test or under testdata, with its text.
func goSources(test *testing.T) map[string]string {
	test.Helper()
	sources := map[string]string{}
	err := filepath.WalkDir(moduleRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "testdata" {
			return filepath.SkipDir // programs for the tests, which Go leaves out of the build too
		}
		if entry.IsDir() && path != moduleRoot && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir // not the module's: tools' folders, such as other checkouts
		}
		if entry.IsDir() && path != moduleRoot && fileExists(filepath.Join(path, "go.mod")) {
			return filepath.SkipDir // a module of its own, such as the official plugins
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sources[path] = string(content)
		return nil
	})
	if err != nil {
		test.Fatal(err)
	}
	return sources
}

// fileExists says whether a file is there.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Every error carries a code from failure, so no error is made any other way.
func TestNoErrorIsMadeWithoutACode(test *testing.T) {
	for path, source := range goSources(test) {
		for _, maker := range []string{"errors.New(", "fmt.Errorf("} {
			if strings.Contains(source, maker) {
				test.Errorf("%s makes an error with %s; declare a code in its errors.go", path, maker)
			}
		}
	}
}

// The reader writes inside a repository only through codebase.Save; the only other file that
// writes is the one keeping its own marks, in its own folder. Git itself runs read-only commands.
func TestOnlyTheSaveWritesInARepository(test *testing.T) {
	allowed := map[string]bool{
		filepath.Join(moduleRoot, "internal/codebase/save.go"):           true,
		filepath.Join(moduleRoot, "internal/ui/mode/review/reviewed.go"): true,
		// what language servers wrote, kept in the reader's own folder as the viewed marks are
		filepath.Join(moduleRoot, "internal/codebase/written.go"): true,
		// old indexes of servers, in their data folder: the reader's own, never a repository
		filepath.Join(moduleRoot, "internal/lsp/indexes.go"): true,
		// the Gradle home of a server that imports Gradle builds, in its data folder, and the models
		// of the projects it imported, there too
		filepath.Join(moduleRoot, "internal/language/jvm/gradlehome.go"): true,
		filepath.Join(moduleRoot, "internal/language/jvm/models.go"):     true,
		// how long a server took to read the projects, in its data folder
		filepath.Join(moduleRoot, "internal/lsp/reading.go"): true,
		// the models of the projects a server imported, in its data folder
		filepath.Join(moduleRoot, "internal/lsp/models.go"): true,
		// the plugins folder, in the reader's own folder, made when the settings open it
		filepath.Join(moduleRoot, "internal/plugins/folder.go"): true,
		// the values set for each plugin's settings, in the reader's own folder, when one changes
		filepath.Join(moduleRoot, "internal/plugins/settings.go"): true,
		// the profiles of keys, in the reader's own folder, when one is made, changed or removed
		filepath.Join(moduleRoot, "internal/ui/shortcut/profile.go"): true,
		// the reader's own folder, moved once from its old name
		filepath.Join(moduleRoot, "cmd/coddy/datafolder.go"): true,
	}
	writers := []string{"os.WriteFile(", "os.Create(", "os.CreateTemp(", "os.OpenFile(", "os.Rename(",
		"os.Remove(", "os.RemoveAll(", "os.Mkdir(", "os.MkdirAll(", "os.Chmod(", "os.Truncate(",
		"os.Symlink(", "os.Link(", "ioutil.WriteFile("}
	for path, source := range goSources(test) {
		for _, writer := range writers {
			if strings.Contains(source, writer) && !allowed[path] {
				test.Errorf("%s writes with %s; only codebase.Save may write in a repository", path, writer)
			}
		}
	}
}

// dependencies lists every package an internal package of this module imports, directly or not.
func dependencies(test *testing.T, name string) []string {
	test.Helper()
	return dependenciesOf(test, "github.com/akrck02/coddy/editor/internal/"+name)
}

// dependenciesOf lists every package a package imports, directly or not, by its import path.
func dependenciesOf(test *testing.T, path string) []string {
	test.Helper()
	command := exec.Command("go", "list", "-deps", path)
	command.Dir = moduleRoot
	output, err := command.Output()
	if err != nil {
		test.Fatalf("go list %s: %v", path, err)
	}
	return strings.Fields(string(output))
}

// directImports lists the packages a package imports itself, by their import paths.
func directImports(test *testing.T, path string) []string {
	test.Helper()
	command := exec.Command("go", "list", "-f", "{{join .Imports \" \"}}", path)
	command.Dir = moduleRoot
	output, err := command.Output()
	if err != nil {
		test.Fatalf("go list %s: %v", path, err)
	}
	return strings.Fields(string(output))
}

// importsAny gives the first of the packages that a package imports, directly or not.
func importsAny(test *testing.T, name string, forbidden ...string) string {
	test.Helper()
	for _, dependency := range dependencies(test, name) {
		for _, path := range forbidden {
			if dependency == path || strings.HasPrefix(dependency, path+"/") {
				return dependency
			}
		}
	}
	return ""
}

// What the reader opens, the text being edited, the servers and the plugins work without a window,
// so each can be tested alone: no package outside ui/ imports one inside it, nor Go UI. The folder
// makes the rule hold for every package, new ones too.
func TestNothingOutsideTheInterfaceImportsIt(test *testing.T) {
	const module = "github.com/akrck02/coddy/editor/"
	interfaces := []string{module + "internal/ui", "github.com/akrck02/go-ui"}
	for _, path := range internalPackages(test) {
		if strings.HasPrefix(path, module+"internal/ui/") {
			continue
		}
		for _, dependency := range dependenciesOf(test, path) {
			for _, forbidden := range interfaces {
				if dependency == forbidden || strings.HasPrefix(dependency, forbidden+"/") {
					test.Errorf("%s imports %s", strings.TrimPrefix(path, module), dependency)
				}
			}
		}
	}
}

// internalPackages lists the import paths of every package under internal/.
func internalPackages(test *testing.T) []string {
	test.Helper()
	command := exec.Command("go", "list", "./internal/...")
	command.Dir = moduleRoot
	output, err := command.Output()
	if err != nil {
		test.Fatalf("go list ./internal/...: %v", err)
	}
	return strings.Fields(string(output))
}

// A pane asks the window for what it needs through an interface of its own, so the arrows only
// point down: the window knows its panes, and no pane knows the window.
func TestNoPaneImportsTheWindow(test *testing.T) {
	for _, pane := range []string{"ui/theme", "ui/controls", "ui/pane", "ui/shortcut", "ui/viewer", "ui/sidebar", "ui/finder", "ui/settings", "ui/navigation"} {
		if found := importsAny(test, pane, "github.com/akrck02/coddy/editor/internal/ui/window"); found != "" {
			test.Errorf("%s imports %s", pane, found)
		}
	}
}

// Git is a version control like any other, built into the plugins: the rest of Coddy imports none
// of it and asks for versioncontrol's contract and its powers, so another can take git's place.
func TestOnlyThePluginsKnowGit(test *testing.T) {
	const module = "github.com/akrck02/coddy/editor/"
	const git = module + "internal/versioncontrol/git"
	for _, path := range internalPackages(test) {
		if path == git || path == module+"internal/plugins" {
			continue
		}
		for _, imported := range directImports(test, path) {
			if imported == git {
				test.Errorf("%s imports %s", strings.TrimPrefix(path, module), imported)
			}
		}
	}
}

// A theme is colours, read from a file: the controls drawn with them build on it, and it knows
// nothing of them, nor of version control, whose states only the controls colour.
func TestTheThemeKnowsNeitherTheControlsNorVersionControl(test *testing.T) {
	forbidden := []string{"github.com/akrck02/coddy/editor/internal/ui/controls", "github.com/akrck02/coddy/editor/internal/versioncontrol"}
	if found := importsAny(test, "ui/theme", forbidden...); found != "" {
		test.Errorf("theme imports %s", found)
	}
}

// The language table is what every other package reads, so it reads none of them: it is data.
func TestTheLanguageTableImportsNothingOfTheReader(test *testing.T) {
	self := "github.com/akrck02/coddy/editor/internal/language"
	for _, dependency := range dependencies(test, "language") {
		if dependency != self && strings.HasPrefix(dependency, "github.com/akrck02/coddy/") {
			test.Errorf("language imports %s", dependency)
		}
	}
}

// Java and Kotlin are one package that main gives the rest of Coddy, through the contracts each
// part asks for (a Layout, a build Reader, lsp.Gradle…): no other package imports it, so another
// language is a package beside it and a few lines in main.
func TestOnlyMainKnowsJava(test *testing.T) {
	const module = "github.com/akrck02/coddy/editor/"
	const jvm = module + "internal/language/jvm"
	for _, path := range internalPackages(test) {
		for _, imported := range directImports(test, path) {
			if imported == jvm {
				test.Errorf("%s imports %s", strings.TrimPrefix(path, module), imported)
			}
		}
	}
}

// The language servers' client asks jvm for its help with Gradle through lsp.Gradle, and jvm knows
// nothing of the protocol, so the arrow points one way and lsp's tests can use the real help.
func TestJavaKnowsNothingOfTheLanguageServers(test *testing.T) {
	if found := importsAny(test, "language/jvm", "github.com/akrck02/coddy/editor/internal/lsp"); found != "" {
		test.Errorf("jvm imports %s", found)
	}
}

// A mode is one package and one line in main: the window holds the modes it is given and imports
// none of them.
func TestTheWindowImportsNoMode(test *testing.T) {
	modes := []string{"github.com/akrck02/coddy/editor/internal/ui/mode/files", "github.com/akrck02/coddy/editor/internal/ui/mode/review", "github.com/akrck02/coddy/editor/internal/ui/mode/uses"}
	if found := importsAny(test, "ui/window", modes...); found != "" {
		test.Errorf("window imports %s", found)
	}
}

// No pane reads a key itself: the keyboard comes in through pane's Keys, and runs the actions of
// shortcut's table, so the help lists every key and a profile can change any of them.
func TestOnlyTheKeysContractReadsTheKeyboard(test *testing.T) {
	const module = "github.com/akrck02/coddy/editor/"
	const keyboard = "github.com/akrck02/go-renderer/input"
	allowed := map[string]bool{module + "internal/ui/pane": true, module + "internal/ui/shortcut": true}
	for _, path := range internalPackages(test) {
		if allowed[path] {
			continue
		}
		for _, imported := range directImports(test, path) {
			if imported == keyboard {
				test.Errorf("%s reads the keyboard itself", strings.TrimPrefix(path, module))
			}
		}
	}
}
