package configuration

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestWhatCoddyKeepsIsInItsOwnFolderOfThePersonsConfiguration(test *testing.T) {
	if runtime.GOOS != "linux" {
		test.Skip("XDG_CONFIG_HOME names the configuration folder on Linux only")
	}
	test.Setenv("XDG_CONFIG_HOME", "/home/someone/.config")
	if path, want := Path("themes"), filepath.Join("/home/someone/.config", "coddy", "themes"); path != want {
		test.Errorf("themes are kept in %q, want %q", path, want)
	}
}

func TestASystemWithoutAConfigurationFolderKeepsNothing(test *testing.T) {
	if runtime.GOOS != "linux" {
		test.Skip("the configuration folder is found from HOME and XDG_CONFIG_HOME on Linux only")
	}
	test.Setenv("XDG_CONFIG_HOME", "")
	test.Setenv("HOME", "")
	if path := Path("themes"); path != "" {
		test.Errorf("with no configuration folder themes are kept in %q, want nowhere", path)
	}
}
