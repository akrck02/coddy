package window

import (
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	ui "github.com/akrck02/go-ui"
)

// The window is the settings' Window: what follows is what the settings screen asks of it.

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

// ChooseDocumentMegabytes changes how much memory the files read may keep; a smaller budget
// forgets the files opened longest ago at once.
func (application *Window) ChooseDocumentMegabytes(megabytes int) {
	application.workspace.SetDocumentMegabytes(megabytes)
}

// DocumentUse is how many files read are kept, and about how many bytes they take.
func (application *Window) DocumentUse() (documents, bytes int) {
	return application.workspace.DocumentUse()
}

// Synchronous tells whether work runs at once, for a capture or a test.
func (application *Window) Synchronous() bool { return application.settings.Synchronous }

// Appearance is the themes to choose from and those chosen, for the settings.
func (application *Window) Appearance() *theme.Appearance { return &application.appearance }

// ChooseIconTheme draws files and folders with an icon theme, nil for Lucide's, from this frame on.
func (application *Window) ChooseIconTheme(context *ui.Context, iconTheme *theme.IconTheme) {
	application.appearance.ChooseIconTheme(iconTheme)
	application.applyTheme(context)
}

// IconThemeName is the name of the icon theme chosen, "" for Lucide's, to start in it the next time.
func (application *Window) IconThemeName() string {
	if application.appearance.IconTheme() == nil {
		return ""
	}
	return application.appearance.IconTheme().Name
}

// ChooseTheme paints the window in a theme, from this frame on.
func (application *Window) ChooseTheme(context *ui.Context, chosen theme.Theme) {
	application.appearance.ChooseTheme(chosen)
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
	application.settingsScreen = settings.New(&application.commands, application.keySections, &application.plugins)
}
