package jvm

import "testing"

func TestAFingerprintChangesWithTheBuildFilesAlone(test *testing.T) {
	project := test.TempDir()
	if Fingerprint(project) != "" {
		test.Error("a folder with no build has a fingerprint")
	}
	write(test, project, map[string]string{"settings.gradle.kts": "rootProject.name = \"lamp\"\n",
		"app/build.gradle.kts": "plugins {}\n", "app/src/Lamp.kt": "object Lamp\n"})
	first := Fingerprint(project)
	write(test, project, map[string]string{"app/src/Lamp.kt": "object Lamp { val beam = 2 }\n",
		"build/tmp/build.gradle": "written by a build\n", ".gradle/gradle.properties": "x=1\n"})
	if Fingerprint(project) != first {
		test.Error("a source, or what a build writes, changed the fingerprint")
	}
	write(test, project, map[string]string{"app/build.gradle.kts": "plugins { kotlin(\"jvm\") }\n"})
	if Fingerprint(project) == first {
		test.Error("a module's build changed and the fingerprint did not")
	}
	write(test, project, map[string]string{"app/build.gradle.kts": "plugins {}\n", "gradle/libs.versions.toml": "[versions]\n"})
	if Fingerprint(project) == first {
		test.Error("the versions catalogue was added and the fingerprint did not change")
	}
}
