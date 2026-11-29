// Package jvm is what Coddy knows of Java and Kotlin beyond the language table: project layout,
// what each file declares, Gradle and Maven builds, Gradle help for servers, and sources of classes in jars.
package jvm

import (
	"regexp"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/tree"
)

// sourceRoot matches the folders Gradle and Maven take sources and resources from:
// src/<source set>/<language or resources>.
var sourceRoot = regexp.MustCompile(`(^|/)src/([A-Za-z0-9_-]+)/(java|kotlin|groovy|scala|resources|res|assets)$`)

// IsProject tells whether a project's files are laid out as Gradle or Maven lay them out.
func IsProject(paths []string) bool {
	for _, path := range paths {
		if isBuildFile(tree.BaseName(path)) || strings.Contains(path, "src/main/java/") || strings.Contains(path, "src/main/kotlin/") {
			return true
		}
	}
	return false
}

// BuildTree makes a project's tree as IntelliJ shows it: modules and source roots marked, and
// packages holding only one package joined with dots ("com.example.lighthouse.lamp").
func BuildTree(paths []string, isChanged func(path string) bool) *tree.Folder {
	root := tree.BuildFolders(paths, isChanged)
	markRoles(root, tree.PlainFolder)
	return root
}

// markRoles marks each folder's role from where it is, and joins the packages of source roots.
func markRoles(folder *tree.Folder, inside tree.FolderRole) {
	for _, path := range folder.Files {
		if isBuildFile(tree.BaseName(path)) && folder.Path != "" {
			folder.Role = tree.ModuleFolder
		}
	}
	for _, child := range folder.Folders {
		switch {
		case inside == tree.SourceRoot || inside == tree.TestRoot:
			child.Role = tree.PackageFolder
			compactPackages(child)
			markRoles(child, inside)
			continue
		case inside == tree.PlainFolder:
			if match := sourceRoot.FindStringSubmatch(child.Path); match != nil {
				test := strings.Contains(strings.ToLower(match[2]), "test")
				resources := match[3] == "resources" || match[3] == "res" || match[3] == "assets"
				switch {
				case resources && test:
					child.Role = tree.TestResourceRoot
				case resources:
					child.Role = tree.ResourceRoot
				case test:
					child.Role = tree.TestRoot
				default:
					child.Role = tree.SourceRoot
				}
				markRoles(child, child.Role)
				continue
			}
		}
		markRoles(child, inside)
	}
}

// compactPackages joins a package with its only package while it holds no files, with a dot.
func compactPackages(folder *tree.Folder) {
	for len(folder.Files) == 0 && len(folder.Folders) == 1 {
		only := folder.Folders[0]
		folder.Name += "." + only.Name
		folder.Path = only.Path
		folder.Folders = only.Folders
		folder.Files = only.Files
	}
}

var declaration = regexp.MustCompile(`(?m)^[ \t]*(?:(?:public|private|protected|internal|abstract|final|sealed|open|static|data|inner|value|fun|strictfp|non-sealed)\s+)*(@interface|annotation\s+class|enum\s+class|enum|interface|record|class|object)\s+([A-Za-z_][A-Za-z0-9_]*)`)

// Declarations shows a Java or Kotlin file by what it declares under its own name, as IntelliJ
// does (tree.Declarations).
var Declarations = declarations{}

type declarations struct{}

// declaringExtensions are the extensions of the files that each declare one thing named as the file.
var declaringExtensions = []string{".java", ".kt"}

// badge is a kind of declaration's letter, and the code role IntelliJ tints it with.
type badge struct{ letter, role string }

// badges are the kinds of declaration by their keyword, as one stands in the source.
var badges = map[string]badge{
	"class":            {"C", "function"},
	"interface":        {"I", "string"},
	"enum":             {"E", "number"},
	"enum class":       {"E", "number"},
	"@interface":       {"@", "string"},
	"annotation class": {"@", "string"},
	"record":           {"R", "keyword"},
	"object":           {"O", "type"},
}

// Reads tells whether a file is a Java or Kotlin source, by its extension as written.
func (declarations) Reads(path string) bool {
	_, found := declaringExtension(path)
	return found
}

// Declared is what the start of a Java or Kotlin source declares under its own name.
func (declarations) Declared(path string, head []byte) (tree.Declaration, bool) {
	extension, found := declaringExtension(path)
	if !found {
		return tree.Declaration{}, false
	}
	name := strings.TrimSuffix(tree.BaseName(path), extension)
	for _, match := range declaration.FindAllSubmatch(head, -1) {
		if string(match[2]) != name {
			continue
		}
		kind := badges[strings.Join(strings.Fields(string(match[1])), " ")]
		return tree.Declaration{Name: name, Letter: kind.letter, Role: kind.role}, true
	}
	return tree.Declaration{}, false
}

// declaringExtension is the extension that makes a file declare one thing named as it, if one does.
func declaringExtension(path string) (string, bool) {
	for _, extension := range declaringExtensions {
		if strings.HasSuffix(path, extension) {
			return extension, true
		}
	}
	return "", false
}

// withoutDeclaringExtension is a file's name without the extension that makes it one declaration.
func withoutDeclaringExtension(name string) string {
	extension, _ := declaringExtension(name) // another file keeps its whole name
	return strings.TrimSuffix(name, extension)
}
