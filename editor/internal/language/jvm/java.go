// Package jvm is what Coddy knows of Java and Kotlin beyond their lines of the language table:
// how their projects are laid out, as IntelliJ shows them (modules, source roots, packages joined
// with dots), what each class file declares, what Gradle and Maven builds publish and depend on,
// the help their language servers need with Gradle (Gradle), and the sources of classes in jars
// (Jars). Only main imports it: it gives each part of Coddy the contract that part asks for.
package jvm

import (
	"regexp"
	"strings"

	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// sourceRoot matches the folders Gradle and Maven take sources and resources from:
// src/<source set>/<language or resources>.
var sourceRoot = regexp.MustCompile(`(^|/)src/([A-Za-z0-9_-]+)/(java|kotlin|groovy|scala|resources|res|assets)$`)

// IsProject tells whether a project's files are laid out as Gradle or Maven lay them out.
func IsProject(paths []string) bool {
	for _, path := range paths {
		if isBuildFile(codebase.BaseName(path)) || strings.Contains(path, "src/main/java/") || strings.Contains(path, "src/main/kotlin/") {
			return true
		}
	}
	return false
}

// BuildTree makes a project's tree as IntelliJ shows a Java or Kotlin project: modules and
// source roots marked, folders outside the roots one by one, and inside a source root the
// packages that hold only one package joined with dots ("com.example.lighthouse.lamp").
func BuildTree(paths []string, isChanged func(path string) bool) *codebase.Folder {
	root := codebase.BuildFolders(paths, isChanged)
	markRoles(root, codebase.PlainFolder)
	return root
}

// markRoles marks each folder's role from where it is, and joins the packages of source roots.
func markRoles(folder *codebase.Folder, inside codebase.FolderRole) {
	for _, path := range folder.Files {
		if isBuildFile(codebase.BaseName(path)) && folder.Path != "" {
			folder.Role = codebase.ModuleFolder
		}
	}
	for _, child := range folder.Folders {
		switch {
		case inside == codebase.SourceRoot || inside == codebase.TestRoot:
			child.Role = codebase.PackageFolder
			compactPackages(child)
			markRoles(child, inside)
			continue
		case inside == codebase.PlainFolder:
			if match := sourceRoot.FindStringSubmatch(child.Path); match != nil {
				test := strings.Contains(strings.ToLower(match[2]), "test")
				resources := match[3] == "resources" || match[3] == "res" || match[3] == "assets"
				switch {
				case resources && test:
					child.Role = codebase.TestResourceRoot
				case resources:
					child.Role = codebase.ResourceRoot
				case test:
					child.Role = codebase.TestRoot
				default:
					child.Role = codebase.SourceRoot
				}
				markRoles(child, child.Role)
				continue
			}
		}
		markRoles(child, inside)
	}
}

// compactPackages joins a package with its only package while it holds no files, with a dot.
func compactPackages(folder *codebase.Folder) {
	for len(folder.Files) == 0 && len(folder.Folders) == 1 {
		only := folder.Folders[0]
		folder.Name += "." + only.Name
		folder.Path = only.Path
		folder.Folders = only.Folders
		folder.Files = only.Files
	}
}

var declaration = regexp.MustCompile(`(?m)^[ \t]*(?:(?:public|private|protected|internal|abstract|final|sealed|open|static|data|inner|value|fun|strictfp|non-sealed)\s+)*(@interface|annotation\s+class|enum\s+class|enum|interface|record|class|object)\s+([A-Za-z_][A-Za-z0-9_]*)`)

// KindOf reads what a source file declares under its own name (Lamp for Lamp.java).
func KindOf(path string, content []byte) language.ClassKind {
	name := codebase.BaseName(path)
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		name = name[:dot]
	}
	for _, match := range declaration.FindAllSubmatch(content, -1) {
		if string(match[2]) != name {
			continue
		}
		keyword := strings.Join(strings.Fields(string(match[1])), " ")
		switch keyword {
		case "interface", "fun interface":
			return language.InterfaceDeclaration
		case "enum", "enum class":
			return language.EnumDeclaration
		case "@interface", "annotation class":
			return language.AnnotationDeclaration
		case "record":
			return language.RecordDeclaration
		case "object":
			return language.ObjectDeclaration
		}
		return language.ClassDeclaration
	}
	return language.NoClass
}

// headSize is how much of a source file is read to find what it declares: the package, the
// imports and the declaration fit in it nearly always.
const headSize = 24 * 1024

// ReadKind reads what a file of a repository's working tree declares under its own name; NoClass
// when it cannot be read.
func ReadKind(repository, path string) language.ClassKind {
	content, err := versioncontrol.ReadOnDisk(repository, path)
	if err != nil {
		return language.NoClass // a file gone or unreadable shows as a plain file
	}
	return KindOf(path, content[:min(len(content), headSize)])
}
