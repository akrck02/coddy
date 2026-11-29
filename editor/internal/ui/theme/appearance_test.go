package theme

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/theme/icontheme"
)

func TestAnAppearanceStartsInTheThemesNamedOrTheDefault(test *testing.T) {
	icons := []icontheme.Theme{{Name: "Harbour"}}
	chosen := NewAppearance(nil, "Dark Modern", false, icons, "Harbour", nil)
	if chosen.Theme().Name != "Dark Modern" || chosen.IconTheme() == nil || chosen.Look().Icons != chosen.IconTheme() {
		test.Fatalf("it starts in %q, icons %v", chosen.Theme().Name, chosen.IconTheme())
	}
	missing := NewAppearance(nil, "Gone", true, icons, "Gone", nil)
	if missing.Theme().Name != DefaultDark || missing.IconTheme() != nil || missing.Look().Icons != nil {
		test.Errorf("with both gone it starts in %q, icons %v; want %q and Lucide's", missing.Theme().Name, missing.IconTheme(), DefaultDark)
	}
}

func TestChoosingAnotherThemeChangesTheLookAndKeepsThePictures(test *testing.T) {
	icons := []icontheme.Theme{{Name: "Harbour"}}
	appearance := NewAppearance(nil, DefaultLight, false, icons, "", nil)
	appearance.ChooseTheme(Find(appearance.Themes(), DefaultDark, true))
	appearance.ChooseIconTheme(&appearance.IconThemes()[0])
	if appearance.Look().Editor != Find(appearance.Themes(), DefaultDark, true).Look.Editor || appearance.Look().Icons == nil {
		test.Fatal("the look is not the dark theme's with Harbour's icons")
	}
	if appearance.Look().Pictures != appearance.Pictures(appearance.IconTheme()) {
		test.Error("an icon theme's pictures are made again, not kept")
	}
}
