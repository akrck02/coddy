package gradle

import (
	"os"
	"path/filepath"
	"strconv"
)

// A server's own Gradle home makes its daemons the reader's to stop, leaving the person's alone.
// Only daemon/ is its own; the rest links to the person's Gradle home, so nothing is made twice.

// idleMilliseconds is how long a daemon waits for another build: longer than a whole import, so
// each Gradle version starts one daemon. Two minutes restarted them in the middle of jdtls's import.
const idleMilliseconds = 30 * 60 * 1000

// sharedFolders link to the person's Gradle home; Gradle locks them file by file across processes.
var sharedFolders = []string{"caches", "wrapper", "jdks", "native"}

// homeOf is the Gradle home of a server, in its data folder.
func homeOf(dataFolder string) string { return filepath.Join(dataFolder, "gradle") }

// prepareHome makes a server's Gradle home and gives the environment pointing at it; nil on failure.
func prepareHome(dataFolder string) []string {
	home := homeOf(dataFolder)
	if err := os.MkdirAll(home, 0o755); err != nil {
		return nil
	}
	properties := "# written by coddy: a daemon of its language servers stops when it is not used\n" +
		"org.gradle.daemon.idletimeout=" + strconv.Itoa(idleMilliseconds) + "\n"
	if os.WriteFile(filepath.Join(home, "gradle.properties"), []byte(properties), 0o644) != nil {
		return nil
	}
	persons := personsHome()
	if _, err := os.Stat(persons); err == nil {
		for _, name := range sharedFolders {
			linkToPersons(home, persons, name)
		}
	}
	return []string{"GRADLE_USER_HOME=" + home}
}

// linkToPersons makes a folder of a server's Gradle home a link to the person's, replacing a real
// folder there, which Gradle can make again.
func linkToPersons(home, persons, name string) {
	own, theirs := filepath.Join(home, name), filepath.Join(persons, name)
	if target, err := os.Readlink(own); err == nil && target == theirs {
		return
	}
	if os.MkdirAll(theirs, 0o755) != nil {
		return
	}
	if os.RemoveAll(own) == nil {
		_ = os.Symlink(theirs, own) // without the link, Gradle makes the folder again in the server's home
	}
}

// personsHome is the Gradle home of the person's own builds.
func personsHome() string {
	if home := os.Getenv("GRADLE_USER_HOME"); home != "" {
		return home
	}
	user, _ := os.UserHomeDir() // with no home, ".gradle" from the working folder: Gradle does the same
	return filepath.Join(user, ".gradle")
}
