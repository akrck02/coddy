package jvm

import "github.com/akrck02/coddy/editor/internal/project/tree"

// Layout lays a Gradle or Maven project out as IntelliJ shows it: modules, source roots and packages.
var Layout tree.Layout = layout{}

type layout struct{}

func (layout) Fits(paths []string) bool { return IsProject(paths) }

func (layout) Tree(paths []string, isChanged func(path string) bool) *tree.Folder {
	return BuildTree(paths, isChanged)
}
