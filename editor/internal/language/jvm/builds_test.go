package jvm

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/language/jvm/gradle"
	"github.com/akrck02/coddy/editor/internal/language/jvm/maven"
	"github.com/akrck02/coddy/editor/internal/project/builds"
)

// buildProject writes files in a folder and lists them, as the reader lists a project's files.
func buildProject(test *testing.T, files map[string]string) (string, []string) {
	folder := test.TempDir()
	var paths []string
	for path, text := range files {
		full := filepath.Join(folder, filepath.FromSlash(path))
		_ = os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			test.Fatal(err)
		}
		paths = append(paths, path)
	}
	return folder, paths
}

func TestAGradleBuildSaysWhatItPublishesAndDependsOn(test *testing.T) {
	folder, files := buildProject(test, map[string]string{
		"settings.gradle": "rootProject.name = 'lamp'\n",
		"build.gradle": "group 'org.lighthouse'\nversion lampVersion\n\ndependencies {\n" +
			"    implementation \"org.harbour:quay:${quayVersion}\"\n" +
			"    api('org.harbour:buoy:1.0')\n" +
			"    implementation \"${keeperGroup}:keeper:1\"\n" +
			"    implementation libs.rope\n}\n",
		"build/tmp/build.gradle": "group 'written.by.a.build'\n",
	})
	build := builds.Read(folder, files, []builds.Reader{gradle.Builds, maven.Builds})
	if !slices.Equal(build.Publishes, []string{"org.lighthouse:lamp"}) {
		test.Errorf("it publishes %v", build.Publishes)
	}
	if !slices.Equal(build.Depends, []string{"org.harbour:buoy", "org.harbour:quay"}) {
		test.Errorf("it depends on %v", build.Depends)
	}
	if !slices.Equal(build.NotUnderstood, []string{"${keeperGroup}:keeper:1", "libs.rope"}) {
		test.Errorf("it did not understand %v", build.NotUnderstood)
	}
}

func TestAMavenBuildTakesItsGroupFromItsParent(test *testing.T) {
	folder, files := buildProject(test, map[string]string{
		"pom.xml": "<project><parent><groupId>org.harbour</groupId></parent><artifactId>quay</artifactId>" +
			"<dependencies><dependency><groupId>org.lighthouse</groupId><artifactId>lamp</artifactId></dependency></dependencies></project>",
	})
	build := builds.Read(folder, files, []builds.Reader{gradle.Builds, maven.Builds})
	if !slices.Equal(build.Publishes, []string{"org.harbour:quay"}) || !slices.Equal(build.Depends, []string{"org.lighthouse:lamp"}) {
		test.Errorf("it publishes %v and depends on %v", build.Publishes, build.Depends)
	}
}

func TestEachReaderReadsOnlyItsOwnBuildFiles(test *testing.T) {
	folder, files := buildProject(test, map[string]string{
		"settings.gradle": "rootProject.name = 'lamp'\n",
		"build.gradle":    "group 'org.lighthouse'\n",
		"pom.xml":         "<project><groupId>org.harbour</groupId><artifactId>quay</artifactId></project>",
	})
	cases := []struct {
		reader    builds.Reader
		publishes []string
	}{
		{gradle.Builds, []string{"org.lighthouse:lamp"}},
		{maven.Builds, []string{"org.harbour:quay"}},
	}
	for _, each := range cases {
		build := builds.Read(folder, files, []builds.Reader{each.reader})
		if !slices.Equal(build.Publishes, each.publishes) {
			test.Errorf("%v publishes %v, not %v", each.reader.Files(), build.Publishes, each.publishes)
		}
	}
}

func TestABuildFileIsKnownByItsName(test *testing.T) {
	for name, known := range map[string]bool{"pom.xml": true, "build.gradle.kts": true, "settings.gradle": true, "go.mod": false, "build.xml": false} {
		if isBuildFile(name) != known {
			test.Errorf("%s is a build file: %v, not %v", name, !known, known)
		}
	}
}
