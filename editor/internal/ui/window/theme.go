package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	ui "github.com/akrck02/go-ui"
)

// findIconTheme is the icon theme of a name among some; nil, Lucide's icons, when it is not there.
func findIconTheme(themes []theme.IconTheme, name string) *theme.IconTheme {
	for index := range themes {
		if themes[index].Name == name {
			return &themes[index]
		}
	}
	return nil
}

// IconPictures are an icon theme's pictures, kept from the first time they are drawn.
func (application *Window) IconPictures(iconTheme *theme.IconTheme) *theme.Pictures {
	if pictures, found := application.iconPictures[iconTheme.Name]; found {
		return pictures
	}
	pictures := theme.NewPictures(application.tellProblem)
	application.iconPictures[iconTheme.Name] = pictures
	return pictures
}

// ChooseIconTheme draws files and folders with an icon theme, nil for Lucide's, from this frame on.
func (application *Window) ChooseIconTheme(context *ui.Context, iconTheme *theme.IconTheme) {
	application.iconTheme = iconTheme
	application.applyTheme(context)
}

// IconThemeName is the name of the icon theme chosen, "" for Lucide's, to start in it the next time.
func (application *Window) IconThemeName() string {
	if application.iconTheme == nil {
		return ""
	}
	return application.iconTheme.Name
}

// IconThemes are the icon themes to choose from in the settings.
func (application *Window) IconThemes() []theme.IconTheme { return application.iconThemes }

// IconTheme is the icon theme drawing the files, nil for Lucide's.
func (application *Window) IconTheme() *theme.IconTheme { return application.iconTheme }

// IconThemesFolder is where a person's own icon themes are read from.
func (application *Window) IconThemesFolder() string {
	if application.settings.IconThemesFolder != "" {
		return application.settings.IconThemesFolder
	}
	return theme.IconThemesFolder()
}

// Themes are the colour themes to choose from in the settings.
func (application *Window) Themes() []theme.Theme { return application.themes }

// ThemesFolder is where a person's own colour themes are read from.
func (application *Window) ThemesFolder() string {
	if application.settings.ThemesFolder != "" {
		return application.settings.ThemesFolder
	}
	return theme.Folder()
}

// ChooseTheme paints the window in a theme, from this frame on.
func (application *Window) ChooseTheme(context *ui.Context, chosen theme.Theme) {
	application.theme = chosen
	application.applyTheme(context)
}

// tellProblem tells of a picture that cannot be drawn, when the window was given how.
func (application *Window) tellProblem(problem error) {
	if application.tell != nil {
		application.tell(problem)
	}
}

// startThemes chooses the theme and the icon theme the window starts in, among those offered.
func (application *Window) startThemes(settings Settings) {
	application.themes = settings.Themes
	if len(application.themes) == 0 {
		application.themes = theme.BuiltIn()
	}
	application.theme = theme.Find(application.themes, settings.Theme, settings.Dark)
	application.iconThemes, application.tell = settings.IconThemes, settings.Tell
	application.iconPictures = map[string]*theme.Pictures{}
	application.pluginPictures = theme.NewPictures(application.tellProblem)
	application.iconTheme = findIconTheme(application.iconThemes, settings.IconTheme)
	application.setLook()
}

// setLook paints the window in the theme chosen, its files and folders drawn with the icon theme
// chosen, if any.
func (application *Window) setLook() {
	application.look = application.theme.Look
	if application.iconTheme != nil {
		application.look.Icons, application.look.Pictures = application.iconTheme, application.IconPictures(application.iconTheme)
	}
}

// ThemeName is the name of the theme chosen, to start in it the next time.
func (application *Window) ThemeName() string { return application.theme.Name }

// applyTheme sets the window's look and gives its theme to the interface.
func (application *Window) applyTheme(context *ui.Context) {
	application.setLook()
	context.Theme = application.look.Theme
}
