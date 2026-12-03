package settings

import "testing"

func TestTheSettingsKeyOpensASectionAndClosesItWhenItShowsAlready(test *testing.T) {
	var screen Screen
	screen.Toggle(Keys)
	if !screen.Open || screen.Section != Keys {
		test.Fatalf("toggling the keys left the settings open %v on section %v", screen.Open, screen.Section)
	}
	screen.Toggle(Plugins)
	if !screen.Open || screen.Section != Plugins {
		test.Fatalf("toggling the plugins from the keys left the settings open %v on section %v", screen.Open, screen.Section)
	}
	screen.Toggle(Plugins)
	if screen.Open {
		test.Error("toggling the plugins shown left the settings open")
	}
}
