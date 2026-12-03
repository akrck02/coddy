package gradle

import (
	"os"
	"path/filepath"
	"testing"
)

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

// write puts files in a folder, making the folders they are in.
func write(test *testing.T, folder string, files map[string]string) {
	for name, content := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			test.Fatal(err)
		}
	}
}
