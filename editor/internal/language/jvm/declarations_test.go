package jvm

import "testing"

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
