package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	ui "github.com/akrck02/go-ui"
)

// What follows are the window's settings: those the program keeps between runs, and the settings
// screen made from the window's models.

// ReadOnly tells whether editing is off for every file.
func (application *Window) ReadOnly() bool { return application.settings.ReadOnly }

// setReadOnly turns editing off for every file, or on again; unsaved edits stay.
func (application *Window) setReadOnly(on bool) {
	application.settings.ReadOnly = on
	application.toast.Say("Editing on: type in a file opened whole")
	if on {
		application.toast.Say("Read-only: files are only read")
	}
}

// DocumentMegabytes is how much memory the files read may keep, to start with it the next time.
func (application *Window) DocumentMegabytes() int { return application.workspace.DocumentMegabytes() }

// IconThemeName is the name of the icon theme chosen, "" for Lucide's, to start in it the next time.
func (application *Window) IconThemeName() string {
	if application.appearance.IconTheme() == nil {
		return ""
	}
	return application.appearance.IconTheme().Name
}

// tellProblem tells of a picture that cannot be drawn, when the window was given how.
func (application *Window) tellProblem(problem error) {
	if application.tell != nil {
		application.tell(problem)
	}
}

// startThemes chooses the theme and the icon theme the window starts in, among those offered.
func (application *Window) startThemes(settings Settings) {
	application.tell = settings.Tell
	application.appearance = theme.NewAppearance(settings.Themes, settings.Theme, settings.Dark, settings.IconThemes, settings.IconTheme, application.tellProblem)
	application.appearance.ThemesFolder, application.appearance.IconThemesFolder = theme.Folder(), theme.IconThemesFolder()
	if settings.ThemesFolder != "" {
		application.appearance.ThemesFolder = settings.ThemesFolder
	}
	if settings.IconThemesFolder != "" {
		application.appearance.IconThemesFolder = settings.IconThemesFolder
	}
}

// ThemeName is the name of the theme chosen, to start in it the next time.
func (application *Window) ThemeName() string { return application.appearance.Theme().Name }

// applyTheme gives the window's theme to the interface.
func (application *Window) applyTheme(context *ui.Context) {
	context.Theme = application.appearance.Look().Theme
}

// startSettingsScreen makes the settings' screen, once the keymap and the plugins are made.
func (application *Window) startSettingsScreen() {
	application.settingsScreen = settings.New(application.models, &application.commands, application.keySections, &application.plugins)
}
