package jvm

import (
	"encoding/xml"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/builds"
)

// MavenBuilds reads Maven builds: each pom.xml, for what it publishes and its dependencies.
var MavenBuilds builds.Reader = maven{}

type maven struct{}

// pom is what the reader takes of a Maven build.
type pom struct {
	GroupID    string `xml:"groupId"`
	ArtifactID string `xml:"artifactId"`
	Parent     struct {
		GroupID string `xml:"groupId"`
	} `xml:"parent"`
	Dependencies []struct {
		GroupID    string `xml:"groupId"`
		ArtifactID string `xml:"artifactId"`
	} `xml:"dependencies>dependency"`
}

var (
	mavenFiles   = []string{"pom.xml"}
	mavenOutputs = []string{"target"}
)

// Files is Maven's one build file.
func (maven) Files() []string { return mavenFiles }

// OutputFolders is where Maven writes what it builds.
func (maven) OutputFolders() []string { return mavenOutputs }

// Read reads each pom of the project; the folder is not needed, as a pom names its artifact.
func (maven) Read(folder string, files []builds.File) builds.Build {
	var build builds.Build
	for _, file := range files {
		readPom(&build, file.Content)
	}
	return build
}

// readPom reads what a pom publishes, its group from its parent's when it has none.
func readPom(build *builds.Build, content []byte) {
	var read pom
	if xml.Unmarshal(content, &read) != nil {
		return
	}
	group := read.GroupID
	if group == "" {
		group = read.Parent.GroupID
	}
	if read.ArtifactID != "" {
		build.Publishes = append(build.Publishes, group+":"+read.ArtifactID)
	}
	for _, dependency := range read.Dependencies {
		coordinate := dependency.GroupID + ":" + dependency.ArtifactID
		if strings.Contains(coordinate, "$") {
			build.NotUnderstood = append(build.NotUnderstood, coordinate)
			continue
		}
		build.Depends = append(build.Depends, coordinate)
	}
}

// isBuildFile tells whether a file name is a build file of Gradle or Maven: "pom.xml".
func isBuildFile(name string) bool {
	return slices.Contains(gradleFiles, name) || slices.Contains(mavenFiles, name)
}
