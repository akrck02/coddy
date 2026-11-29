package plugins

import (
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
)

var officialFolder = filepath.Join("..", "..", "..", "plugins")

func TestGitIsBuiltInAndOnUnlessTurnedOff(test *testing.T) {
	builtIn := BuiltIn(nil)
	if len(builtIn) != 1 || builtIn[0].Name != gitName || !builtIn[0].BuiltIn || !builtIn[0].On || gitOff(builtIn) {
		test.Fatalf("the built-in plugins are %+v, want git on", builtIn)
	}
	if !gitOff(BuiltIn([]string{gitName})) {
		test.Error("git named off is on")
	}
	if gitOff(nil) {
		test.Error("git is off with no plugin listed: a window without plugins would read no repository")
	}
}

func TestCoddysOwnPluginsSayCoddyMadeThem(test *testing.T) {
	folders, err := filepath.Glob(filepath.Join(officialFolder, "*", manifest.FileName))
	if err != nil || len(folders) == 0 {
		test.Fatalf("no plugin found in %s: %v", officialFolder, err)
	}
	for _, path := range folders {
		manifest, err := manifest.Read(filepath.Dir(path))
		if err != nil || manifest.Author != "Coddy" {
			test.Errorf("%s is by %q: %v", path, manifest.Author, err)
		}
	}
	if git := BuiltIn(nil)[0]; git.Author != "Coddy" {
		test.Errorf("git is by %q", git.Author)
	}
}

// The author's word alone could be copied by anyone.
func TestOnlyCoddysOwnPluginsAreVerified(test *testing.T) {
	cases := []struct {
		plugin *Plugin
		want   bool
	}{
		{BuiltIn(nil)[0], true},
		{&Plugin{Manifest: manifest.Manifest{Name: "go", Author: coddyAuthor}}, true},
		{&Plugin{Manifest: manifest.Manifest{Name: "lamp", Author: coddyAuthor}}, false},
		{&Plugin{Manifest: manifest.Manifest{Name: "go", Author: "Someone"}}, false},
	}
	for _, each := range cases {
		if got := isVerified(each.plugin); got != each.want {
			test.Errorf("%s by %q verified is %v, want %v", each.plugin.Name, each.plugin.Author, got, each.want)
		}
	}
}
