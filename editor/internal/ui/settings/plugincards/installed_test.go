package plugincards

import "testing"

// The program starts again once the window closes only when a person asked for it.
func TestTheProgramIsAskedToStartAgainOnlyAfterARestart(test *testing.T) {
	installed := NewInstalled(nil, test.TempDir(), nil, func(string) {}, func(error) {})
	if installed.RestartAsked() {
		test.Fatal("plugins nobody restarted ask to start again")
	}
	installed.Restart()
	if !installed.RestartAsked() {
		test.Error("plugins restarted do not ask to start again")
	}
}
