package jvm

import (
	"os"
	"path/filepath"
	"strings"
)

// kotlin-lsp imports every Gradle project on every start. The reader keeps each project's model
// with a fingerprint of its build files, so an unchanged project skips the import: the fingerprint
// is Gradle's business, and the model's parts kotlin-lsp's.

// KotlinModels reads the workspace models kotlin-lsp exports (datafolder.ModelParts).
var KotlinModels = kotlinModels{}

type kotlinModels struct{}

// Part is a project's part of an exported model, and how many modules it holds. Paths may be
// written as given or with links resolved: kotlin-lsp resolves some links and not others.
func (kotlinModels) Part(whole map[string]any, project string) (map[string]any, int) {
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
func (kotlinModels) Modules(model map[string]any) int { return len(listOf(model["modules"])) }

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
