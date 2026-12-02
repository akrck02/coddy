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
			return filepath.SkipDir
		}
		if entry.IsDir() && path != moduleRoot && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir // tools' folders, such as other checkouts
		}
		if entry.IsDir() && path != moduleRoot && fileExists(filepath.Join(path, "go.mod")) {
			return filepath.SkipDir // a module of its own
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

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestNoErrorIsMadeWithoutACode(test *testing.T) {
	for path, source := range goSources(test) {
		for _, maker := range []string{"errors.New(", "fmt.Errorf("} {
			if strings.Contains(source, maker) {
				test.Errorf("%s makes an error with %s; declare a code in its errors.go", path, maker)
			}
		}
	}
}

// Every other file allowed writes only in the reader's own folder or a server's data folder.
func TestOnlyTheSaveWritesInARepository(test *testing.T) {
	allowed := map[string]bool{
		filepath.Join(moduleRoot, "internal/project/document/save.go"):             true,
		filepath.Join(moduleRoot, "internal/ui/mode/review/reviewed.go"):           true,
		filepath.Join(moduleRoot, "internal/project/serverfiles/serverfiles.go"):   true,
		filepath.Join(moduleRoot, "internal/languageserver/datafolder/indexes.go"): true,
		filepath.Join(moduleRoot, "internal/language/jvm/gradle/home.go"):          true,
		filepath.Join(moduleRoot, "internal/languageserver/datafolder/reading.go"): true,
		filepath.Join(moduleRoot, "internal/languageserver/datafolder/models.go"):  true,
		filepath.Join(moduleRoot, "internal/plugins/folder.go"):                    true,
		filepath.Join(moduleRoot, "internal/plugins/settings.go"):                  true,
		filepath.Join(moduleRoot, "internal/ui/shortcut/keyprofile/profile.go"):    true,
		filepath.Join(moduleRoot, "cmd/coddy/datafolder.go"):                       true,
	}
	writers := []string{"os.WriteFile(", "os.Create(", "os.CreateTemp(", "os.OpenFile(", "os.Rename(",
		"os.Remove(", "os.RemoveAll(", "os.Mkdir(", "os.MkdirAll(", "os.Chmod(", "os.Truncate(",
		"os.Symlink(", "os.Link(", "ioutil.WriteFile("}
	for path, source := range goSources(test) {
		for _, writer := range writers {
			if strings.Contains(source, writer) && !allowed[path] {
				test.Errorf("%s writes with %s; only document.Save may write in a repository", path, writer)
			}
		}
	}
}

// dependencies lists every package an internal package imports, directly or not.
func dependencies(test *testing.T, name string) []string {
	test.Helper()
	return dependenciesOf(test, "github.com/akrck02/coddy/editor/internal/"+name)
}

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

// importsAny gives the first of the forbidden packages that a package imports, directly or not.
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

// Everything outside ui/ works without a window, so each part can be tested alone.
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

// A pane asks the window for what it needs through an interface of its own.
func TestNoPaneImportsTheWindow(test *testing.T) {
	for _, pane := range []string{"ui/theme", "ui/theme/icontheme", "ui/controls", "ui/pane", "ui/frame", "ui/kept", "ui/linewrap", "ui/shortcut", "ui/shortcut/keyprofile", "ui/viewer", "ui/viewer/title", "ui/sidebar", "ui/sidebar/wordfilter", "ui/finder", "ui/settings", "ui/settings/keymap", "ui/settings/plugincards", "ui/navigation", "ui/navigation/usesearch", "ui/pluginmenu", "ui/titlebar", "ui/notes", "ui/dialogs", "ui/chosenfolder", "ui/servers", "ui/statusbar", "ui/moderail", "ui/declarations"} {
		if found := importsAny(test, pane, "github.com/akrck02/coddy/editor/internal/ui/window"); found != "" {
			test.Errorf("%s imports %s", pane, found)
		}
	}
}

// The keys are a base concept: they know no pane, workspace or file, so any part of Coddy can read them.
func TestTheKeysKnowNoPaneNorWorkspace(test *testing.T) {
	const internal = "github.com/akrck02/coddy/editor/internal/"
	for _, keys := range []string{"ui/frame", "ui/shortcut", "ui/shortcut/keyprofile"} {
		if found := importsAny(test, keys, internal+"ui/pane", internal+"workspace", internal+"project"); found != "" {
			test.Errorf("%s imports %s", keys, found)
		}
	}
}

// Git is a built-in plugin, so another version control can take its place.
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

func TestTheThemeKnowsNeitherTheControlsNorVersionControl(test *testing.T) {
	forbidden := []string{"github.com/akrck02/coddy/editor/internal/ui/controls", "github.com/akrck02/coddy/editor/internal/versioncontrol"}
	if found := importsAny(test, "ui/theme", forbidden...); found != "" {
		test.Errorf("theme imports %s", found)
	}
}

func TestTheLanguageTableImportsNothingOfTheReader(test *testing.T) {
	self := "github.com/akrck02/coddy/editor/internal/language"
	for _, dependency := range dependencies(test, "language") {
		if dependency != self && strings.HasPrefix(dependency, "github.com/akrck02/coddy/") {
			test.Errorf("language imports %s", dependency)
		}
	}
}

// The machine is a base concept: what the computer has to give, for whatever is built on it.
func TestTheMachineImportsNothingOfTheReader(test *testing.T) {
	self := "github.com/akrck02/coddy/editor/internal/machine"
	for _, dependency := range dependencies(test, "machine") {
		if dependency != self && strings.HasPrefix(dependency, "github.com/akrck02/coddy/") {
			test.Errorf("machine imports %s", dependency)
		}
	}
}

// Another language is then a package beside jvm and a few lines in main. jvm's own gradle and
// maven are part of it, so jvm may import them; nothing else may.
func TestOnlyMainKnowsJava(test *testing.T) {
	const module = "github.com/akrck02/coddy/editor/"
	const jvm = module + "internal/language/jvm"
	inJava := func(path string) bool { return path == jvm || strings.HasPrefix(path, jvm+"/") }
	for _, path := range internalPackages(test) {
		if inJava(path) {
			continue
		}
		for _, imported := range directImports(test, path) {
			if inJava(imported) {
				test.Errorf("%s imports %s", strings.TrimPrefix(path, module), imported)
			}
		}
	}
}

// lsp asks for Gradle's help through its own contracts (languageserver.Home, datafolder.Builds, datafolder.ModelParts).
func TestJavaKnowsNothingOfTheLanguageServers(test *testing.T) {
	for _, name := range []string{"language/jvm", "language/jvm/gradle", "language/jvm/maven"} {
		if found := importsAny(test, name, "github.com/akrck02/coddy/editor/internal/languageserver"); found != "" {
			test.Errorf("%s imports %s", name, found)
		}
	}
}

// A mode is one package and one line in main.
func TestTheWindowImportsNoMode(test *testing.T) {
	modes := []string{"github.com/akrck02/coddy/editor/internal/ui/mode/files", "github.com/akrck02/coddy/editor/internal/ui/mode/review", "github.com/akrck02/coddy/editor/internal/ui/mode/uses", "github.com/akrck02/coddy/editor/internal/ui/mode/pluginmode"}
	if found := importsAny(test, "ui/window", modes...); found != "" {
		test.Errorf("window imports %s", found)
	}
}

// Every key goes through shortcut's table, so the help lists it and a profile can change it.
func TestOnlyTheKeysContractReadsTheKeyboard(test *testing.T) {
	const module = "github.com/akrck02/coddy/editor/"
	const keyboard = "github.com/akrck02/go-renderer/input"
	allowed := map[string]bool{module + "internal/ui/frame": true, module + "internal/ui/shortcut": true}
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
