package plugincards

import (
	"path/filepath"
	"testing"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
)

// People learn a plugin's colour, and plugins side by side do not all share one.
func TestTheAutomaticBadgeIsTheSameColourEachTimeAndDiffersBetweenNames(test *testing.T) {
	names := []string{"go", "java", "kotlin", "git", "lamp", "github"}
	colours := map[[4]float32]bool{}
	for _, name := range names {
		first, again := badgeOf(&plugins.Plugin{Manifest: manifest.Manifest{Name: name}}), badgeOf(&plugins.Plugin{Manifest: manifest.Manifest{Name: name}})
		if first.Colour != again.Colour {
			test.Errorf("%s is %v, then %v", name, first.Colour, again.Colour)
		}
		colours[first.Colour] = true
	}
	if len(colours) < 3 {
		test.Errorf("%d names share %d colours, want at least 3", len(names), len(colours))
	}
	if badge := badgeOf(&plugins.Plugin{Manifest: manifest.Manifest{Name: "kotlin"}}); badge.Initial != "K" || badge.Icon != "" || badge.File != "" {
		test.Errorf("kotlin's automatic badge is %+v, want its initial K", badge)
	}
}

func TestABadgeIsALucideIconOrAFileInsideThePluginsFolder(test *testing.T) {
	folder := filepath.Join("plugins", "lamp")
	cases := []struct {
		icon, lucide, file string
	}{
		{icon: "coffee", lucide: "coffee"},
		{icon: "icon.svg", file: filepath.Join(folder, "icon.svg")},
		{icon: "pictures/Icon.PNG", file: filepath.Join(folder, "pictures", "Icon.PNG")},
		{icon: "../other/icon.svg"},
		{icon: "/etc/icon.svg"},
	}
	for _, each := range cases {
		badge := badgeOf(&plugins.Plugin{Manifest: manifest.Manifest{Name: "lamp", Icon: each.icon}, Folder: folder})
		if badge.Icon != each.lucide || badge.File != each.file || badge.Initial != "L" {
			test.Errorf("the icon %q makes %+v, want the icon %q and the file %q", each.icon, badge, each.lucide, each.file)
		}
	}
}
