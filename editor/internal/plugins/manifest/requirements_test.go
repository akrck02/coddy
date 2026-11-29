package manifest

import (
	"slices"
	"testing"
)

// Any Linux still has the system's list to fall back on.
func TestADistributionsCommandsComeBeforeTheSystems(test *testing.T) {
	byPlatform := map[string][]string{
		"fedora": {"sudo dnf install lamp"},
		"arch":   {"sudo pacman -S lamp"},
		"linux":  {"brew install lamp"},
		"darwin": {"brew install lamp"},
	}
	cases := []struct {
		system, distribution string
		want                 []string
	}{
		{"linux", "fedora", []string{"sudo dnf install lamp", "brew install lamp"}},
		{"linux", "arch", []string{"sudo pacman -S lamp", "brew install lamp"}},
		{"linux", "debian", []string{"brew install lamp"}},
		{"linux", "", []string{"brew install lamp"}},
		{"darwin", "", []string{"brew install lamp"}},
	}
	for _, each := range cases {
		if got := installCommands(byPlatform, each.system, each.distribution); !slices.Equal(got, each.want) {
			test.Errorf("%s %q offers %v, want %v", each.system, each.distribution, got, each.want)
		}
	}
}
