package window

import (
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/theme/icontheme"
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
	application.appearance.ThemesFolder, application.appearance.IconThemesFolder = theme.Folder(), icontheme.Folder()
	if settings.ThemesFolder != "" {
		application.appearance.ThemesFolder = settings.ThemesFolder
	}
	if settings.IconThemesFolder != "" {
		application.appearance.IconThemesFolder = settings.IconThemesFolder
	}
}

// applyTheme gives the window's theme to the interface.
func (application *Window) applyTheme(context *ui.Context) {
	context.Theme = application.appearance.Look().Theme
}

// startSettingsScreen makes the settings' screen, once the keymap and the plugins are made.
func (application *Window) startSettingsScreen() {
	application.settingsScreen = settings.New(application.models, &application.commands, application.keySections, &application.plugins)
}

// Preferences are what the reader chose while the window ran, kept to start the same the next time.
type Preferences struct {
	OnlyChanged, ReadOnly, SidebarFolded, HidesStatus bool
	// Theme and IconTheme name those chosen, IconTheme "" for Lucide's icons
	Theme, IconTheme  string
	KeyProfile        string
	DocumentMegabytes int
	Folders           []string
	Plugins           []*plugins.Plugin
}

// Preferences are what the reader chose, as the window is now.
func (application *Window) Preferences() Preferences {
	chosen := Preferences{
		OnlyChanged: application.sidebar.OnlyChanged(), ReadOnly: application.settings.ReadOnly,
		SidebarFolded: application.sidebarFold.folded, HidesStatus: application.sidebar.HidesStatus,
		Theme: application.appearance.Theme().Name, KeyProfile: application.commands.Chosen(),
		DocumentMegabytes: application.workspace.Documents.Megabytes(), Folders: application.workspace.Folders,
		Plugins: application.settings.Plugins,
	}
	if icons := application.appearance.IconTheme(); icons != nil {
		chosen.IconTheme = icons.Name
	}
	return chosen
}
