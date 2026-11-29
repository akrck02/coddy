package jvm

import (
	"regexp"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/tree"
)

// Layout lays a Gradle or Maven project out as IntelliJ shows it: modules, source roots and packages.
var Layout tree.Layout = layout{}

type layout struct{}

func (layout) Fits(paths []string) bool { return IsProject(paths) }

func (layout) Tree(paths []string, isChanged func(path string) bool) *tree.Folder {
	return BuildTree(paths, isChanged)
}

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

// isBuildFile tells whether a file name is a build file of Gradle or Maven: "pom.xml".
func isBuildFile(name string) bool {
	return slices.Contains(gradleFiles, name) || slices.Contains(mavenFiles, name)
}
