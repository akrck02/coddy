package jvm

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/project/tree"
)

func TestAJavaTreeMarksRootsAndJoinsPackages(test *testing.T) {
	root := BuildTree([]string{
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

func TestAFileIsShownByWhatItDeclaresUnderItsName(test *testing.T) {
	cases := map[string]string{
		"public interface Lamp extends Light {":               "I",
		"@SuppressWarnings(\"x\")\npublic final class Lamp {": "C",
		"enum class Lamp { ON, OFF }":                         "E",
		"public @interface Lamp {}":                           "@",
		"public record Lamp(int watts) {}":                    "R",
		"object Lamp {":                                       "O",
	}
	for source, want := range cases {
		if declared, found := Declarations.Declared("src/Lamp.kt", []byte(source)); !found || declared.Letter != want || declared.Name != "Lamp" || declared.Role == "" {
			test.Errorf("%q is shown as %+v (%t), want %q", source, declared, found, want)
		}
	}
	if _, found := Declarations.Declared("src/Lamp.kt", []byte("data class Beam(val x: Int)\nfun lamp() = 1")); found {
		test.Error("a file of functions is shown as a declaration")
	}
	if Declarations.Reads("build.gradle.kts") || !Declarations.Reads("Lamp.java") {
		test.Error("the files read are not the Java and Kotlin sources")
	}
}
