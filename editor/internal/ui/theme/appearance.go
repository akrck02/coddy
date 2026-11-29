package theme

import "github.com/akrck02/coddy/editor/internal/ui/theme/icontheme"

// Appearance is how the reader looks and what it may look like: the colour themes and icon themes
// to choose from, the ones chosen, and each icon theme's pictures, kept from the first time they
// are drawn. Its Look changes only when another theme is chosen.
type Appearance struct {
	themes     []Theme
	iconThemes []icontheme.Theme
	theme      Theme
	iconTheme  *icontheme.Theme // nil for Lucide's icons
	pictures   map[string]*Pictures
	tell       func(problem error)
	look       Look
	// ThemesFolder and IconThemesFolder are where a person's own themes and icon themes are read from
	ThemesFolder, IconThemesFolder string
}

// NewAppearance chooses, among the themes and icon themes offered, those named; a theme not there
// is the default for dark or light, and an icon theme not there is Lucide's. With no themes
// offered, the built-in ones are. tell is told of a picture that cannot be drawn.
func NewAppearance(themes []Theme, themeName string, dark bool, iconThemes []icontheme.Theme, iconThemeName string, tell func(problem error)) Appearance {
	if len(themes) == 0 {
		themes = BuiltIn()
	}
	appearance := Appearance{themes: themes, iconThemes: iconThemes, theme: Find(themes, themeName, dark),
		pictures: map[string]*Pictures{}, tell: tell}
	appearance.iconTheme = findIconTheme(iconThemes, iconThemeName)
	appearance.setLook()
	return appearance
}

// findIconTheme is the icon theme of a name among some; nil, Lucide's icons, when it is not there.
func findIconTheme(themes []icontheme.Theme, name string) *icontheme.Theme {
	for index := range themes {
		if themes[index].Name == name {
			return &themes[index]
		}
	}
	return nil
}

// Themes are the colour themes to choose from.
func (appearance *Appearance) Themes() []Theme { return appearance.themes }

// Theme is the colour theme chosen.
func (appearance *Appearance) Theme() Theme { return appearance.theme }

// IconThemes are the icon themes to choose from.
func (appearance *Appearance) IconThemes() []icontheme.Theme { return appearance.iconThemes }

// icontheme.Theme is the icon theme chosen, nil for Lucide's.
func (appearance *Appearance) IconTheme() *icontheme.Theme { return appearance.iconTheme }

// Look is the theme chosen's look, its files and folders drawn with the icon theme chosen, if any.
func (appearance *Appearance) Look() Look { return appearance.look }

// ChooseTheme paints in a colour theme from now on.
func (appearance *Appearance) ChooseTheme(chosen Theme) {
	appearance.theme = chosen
	appearance.setLook()
}

// ChooseIconTheme draws files and folders with an icon theme from now on, nil for Lucide's.
func (appearance *Appearance) ChooseIconTheme(chosen *icontheme.Theme) {
	appearance.iconTheme = chosen
	appearance.setLook()
}

// Pictures are an icon theme's pictures, kept from the first time they are drawn.
func (appearance *Appearance) Pictures(iconTheme *icontheme.Theme) *Pictures {
	if pictures, found := appearance.pictures[iconTheme.Name]; found {
		return pictures
	}
	pictures := NewPictures(appearance.tell)
	appearance.pictures[iconTheme.Name] = pictures
	return pictures
}

// setLook makes the look of the themes chosen.
func (appearance *Appearance) setLook() {
	appearance.look = appearance.theme.Look
	if appearance.iconTheme != nil {
		appearance.look.Icons, appearance.look.Pictures = appearance.iconTheme, appearance.Pictures(appearance.iconTheme)
	}
}
