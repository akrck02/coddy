package jvm

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/project/tree"
)

func TestAGradleOrMavenProjectIsLaidOutAsIntelliJShowsIt(test *testing.T) {
	for _, build := range []string{"build.gradle", "pom.xml"} {
		paths := []string{build, "core/" + build, "core/src/main/java/com/example/lamp/Light.java"}
		layout := tree.LayoutOf([]tree.Layout{Layout}, paths)
		if layout != Layout {
			test.Fatalf("a project with %s took %T, want the Java layout", build, layout)
		}
		if core := layout.Tree(paths, nil).Folders[0]; core.Role != tree.ModuleFolder {
			test.Errorf("in a project with %s, core has role %d, want a module", build, core.Role)
		}
	}
}

func TestAProjectWithoutABuildFileIsNotLaidOutAsJava(test *testing.T) {
	if Layout.Fits([]string{"lamp/light.go", "README.md"}) {
		test.Error("a Go project fits the Java layout")
	}
}

func TestAJavaTreeMarksRootsAndJoinsPackages(test *testing.T) {
	root := Layout.Tree([]string{
		"build.gradle",
		"core/build.gradle",
		"core/src/main/java/com/example/lighthouse/Lamp.java",
		"core/src/main/java/com/example/lighthouse/beam/Beam.java",
		"core/src/main/resources/lamp.properties",
		"core/src/test/java/com/example/lighthouse/LampTest.java",
	}, nil)
	core := root.Folders[0]
	if core.Name != "core" || core.Role != tree.ModuleFolder {
		test.Fatalf("the module is %q with role %d", core.Name, core.Role)
	}
	main := core.Folders[0].Folders[0] // core/src/main
	java, resources := main.Folders[0], main.Folders[1]
	if java.Role != tree.SourceRoot || resources.Role != tree.ResourceRoot {
		test.Errorf("src/main's roots are %d and %d", java.Role, resources.Role)
	}
	packages := java.Folders[0]
	if packages.Name != "com.example.lighthouse" || packages.Role != tree.PackageFolder || packages.Path != "core/src/main/java/com/example/lighthouse" {
		test.Errorf("the packages are %q (%d) at %s", packages.Name, packages.Role, packages.Path)
	}
	testRoot := core.Folders[0].Folders[1].Folders[0]
	if testRoot.Role != tree.TestRoot {
		test.Errorf("src/test/java has role %d", testRoot.Role)
	}
}
