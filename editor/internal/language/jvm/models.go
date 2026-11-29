package jvm

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// kotlin-lsp imports every Gradle project on every start. The reader keeps each project's model
// (workspace.json) with a fingerprint of its build files, so an unchanged project skips the import.

const (
	modelsFolder    = "models"      // in the server's data folder, a folder per project
	fingerprintFile = "build-files" // beside the model, the fingerprint of the build files it is of
	exportFolder    = "export"      // in modelsFolder, where the server writes the whole model
)

// modelFile repeats lsp.ModelFile, as this package does not import lsp.
const modelFile = "workspace.json"

// modelFiles are the Gradle build files whose change makes a model old.
var modelFiles = append(slices.Clone(GradleBuilds.Files()), "gradle.properties", "libs.versions.toml", "gradle-wrapper.properties")

// ExportFolder is the folder of a server's data folder it is asked to export its model into.
func ExportFolder(dataFolder string) string {
	return filepath.Join(dataFolder, modelsFolder, exportFolder)
}

// notBuildFolders are folders no build file is looked for in: what builds and tools write.
var notBuildFolders = []string{"build", "out", "target", "node_modules"}

// Fingerprint is a hash of a project's build files, their places and contents; "" when it has none.
func Fingerprint(project string) string {
	hash, found := md5.New(), false
	_ = filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error { // skips what it cannot read
		switch {
		case err != nil:
			return nil
		case entry.IsDir() && path != project && (strings.HasPrefix(entry.Name(), ".") || slices.Contains(notBuildFolders, entry.Name())):
			return filepath.SkipDir
		case entry.IsDir() || !slices.Contains(modelFiles, entry.Name()):
			return nil
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		relative, _ := filepath.Rel(project, path)
		hash.Write([]byte(relative + "\x00"))
		hash.Write(content)
		hash.Write([]byte{0})
		found = true
		return nil
	})
	if !found {
		return ""
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// ModelFolder is the stand-in folder in a server's data folder that holds a project's model.
func ModelFolder(dataFolder, project string) string {
	hash := md5.Sum([]byte(project))
	return filepath.Join(dataFolder, modelsFolder, hex.EncodeToString(hash[:]))
}

// HasModel tells whether a project has a model kept with the fingerprint its build files have now.
func HasModel(dataFolder, project, fingerprint string) bool {
	if fingerprint == "" {
		return false
	}
	folder := ModelFolder(dataFolder, project)
	kept, err := os.ReadFile(filepath.Join(folder, fingerprintFile))
	if err != nil || strings.TrimSpace(string(kept)) != fingerprint {
		return false
	}
	_, err = os.Stat(filepath.Join(folder, modelFile))
	return err == nil
}

// KeepModel writes a project's model and the fingerprint of the build files it is of.
func KeepModel(dataFolder, project, fingerprint string, model map[string]any) error {
	folder := ModelFolder(dataFolder, project)
	content, err := json.Marshal(model)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, modelFile), content, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, fingerprintFile), []byte(fingerprint+"\n"), 0o644)
}

// ModelOf is a project's part of an exported model, and how many modules it holds. Paths may be
// written as given or with links resolved: kotlin-lsp resolves some links and not others.
func ModelOf(whole map[string]any, project string) (map[string]any, int) {
	folders := []string{project}
	if real, err := filepath.EvalSymlinks(project); err == nil && real != project {
		folders = append(folders, real)
	}
	part := map[string]any{}
	for key, value := range whole {
		part[key] = value
	}
	var modules []any
	names, used := map[string]bool{}, map[string]map[string]bool{"library": {}, "sdk": {}}
	for _, each := range listOf(whole["modules"]) {
		module, _ := each.(map[string]any)
		if module == nil || !moduleIn(module, folders) {
			continue
		}
		modules = append(modules, module)
		names[stringOf(module["name"])] = true
		for _, dependency := range listOf(module["dependencies"]) {
			if fields, _ := dependency.(map[string]any); fields != nil && used[stringOf(fields["type"])] != nil {
				used[stringOf(fields["type"])][stringOf(fields["name"])] = true
			}
		}
	}
	part["modules"] = modules
	part["libraries"] = named(whole["libraries"], "name", used["library"])
	part["sdks"] = named(whole["sdks"], "name", used["sdk"])
	part["kotlinSettings"] = named(whole["kotlinSettings"], "module", names)
	part["javaSettings"] = named(whole["javaSettings"], "module", names)
	return part, len(modules)
}

// moduleIn tells whether a module is a project's, by its content roots, or else its build: a build
// copied from another checkout names that one.
func moduleIn(module map[string]any, folders []string) bool {
	for _, root := range listOf(module["contentRoots"]) {
		if fields, _ := root.(map[string]any); fields != nil && inFolder(stringOf(fields["path"]), folders) {
			return true
		}
	}
	return inFolder(stringOf(module["externalProjectPath"]), folders)
}

// homeMark is how kotlin-lsp writes the person's home folder at the start of a path of its model.
const homeMark = "<HOME>"

// inFolder tells whether a model path is one of some folders or in one, reading homeMark back.
func inFolder(path string, folders []string) bool {
	if rest, marked := strings.CutPrefix(path, homeMark); marked {
		if home, err := os.UserHomeDir(); err == nil {
			path = home + rest
		}
	}
	for _, folder := range folders {
		if path != "" && (path == folder || strings.HasPrefix(path, folder+string(filepath.Separator))) {
			return true
		}
	}
	return false
}

// named are the entries of a model list whose field is one of some names; empty, not nil, for none.
func named(list any, field string, names map[string]bool) []any {
	chosen := []any{}
	for _, each := range listOf(list) {
		if fields, _ := each.(map[string]any); fields != nil && names[stringOf(fields[field])] {
			chosen = append(chosen, each)
		}
	}
	return chosen
}

// Modules tells how many modules a model holds, of every project.
func Modules(model map[string]any) int { return len(listOf(model["modules"])) }

// listOf is a value of a model read as a list; nil when it is none.
func listOf(value any) []any {
	list, _ := value.([]any)
	return list
}

// stringOf is a value of a model read as text; "" when it is none.
func stringOf(value any) string {
	text, _ := value.(string)
	return text
}
