package jvm

import (
	"crypto/md5"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// modelFiles are the Gradle build files whose change makes a model old.
var modelFiles = append(slices.Clone(GradleBuilds.Files()), "gradle.properties", "libs.versions.toml", "gradle-wrapper.properties")

// notBuildFolders are folders no build file is looked for in: what builds and tools write.
var notBuildFolders = []string{"build", "out", "target", "node_modules"}

// Fingerprint is a hash of a project's build files, their places and contents; "" when it has none.
func Fingerprint(project string) string {
	hash, found := md5.New(), false
	_ = filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error { // skips what it cannot read
		switch {
		case err != nil:
			return nil
		case entry.IsDir() && path != project && (strings.HasPrefix(entry.Name(), ".") || slices.Contains(notBuildFolders, entry.Name())):
			return filepath.SkipDir
		case entry.IsDir() || !slices.Contains(modelFiles, entry.Name()):
			return nil
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		relative, _ := filepath.Rel(project, path)
		hash.Write([]byte(relative + "\x00"))
		hash.Write(content)
		hash.Write([]byte{0})
		found = true
		return nil
	})
	if !found {
		return ""
	}
	return hex.EncodeToString(hash.Sum(nil))
}
