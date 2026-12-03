// Package window is the reader's window: projects and their files on the left, a file or its diff on
// the right, a finder over every file, all moved through from the keyboard. It holds the panes,
// answers what they ask of it, and writes a file only when the person saves it.
package window

import (
	"sync/atomic"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/chosenfolder"
	"github.com/akrck02/coddy/editor/internal/ui/declarations"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/pluginmenu"
	"github.com/akrck02/coddy/editor/internal/ui/servers"
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/settings/keymap"
	"github.com/akrck02/coddy/editor/internal/ui/settings/plugincards"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/statusbar"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/theme/icontheme"
	"github.com/akrck02/coddy/editor/internal/ui/titlebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/watch"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uidrive"
	platform "github.com/akrck02/go-ui/window"
)

// Settings are what the reader starts with.
type Settings struct {
	Folders     []string // repositories, or folders of repositories, to open
	Base        string   // the ref every project is compared against; empty = each one's default branch
	WorkingTree bool     // count the changes not committed yet
	// Theme names the theme to start in, among Themes; when it is not there, Dark picks Zed's One
	// Dark or One Light.
	Theme string
	Dark  bool
	// Themes are the themes the settings offer; nil offers the reader's own.
	Themes []theme.Theme
	// ThemesFolder is the folder the settings say a person's own themes are read from; "" is the
	// reader's own.
	ThemesFolder string
	// IconTheme names the icon theme files and folders are drawn with, among IconThemes; "" or
	// one not there draws Lucide's icons, tinted by the theme.
	IconTheme string
	// IconThemes are the icon themes the settings offer, besides Lucide's.
	IconThemes []icontheme.Theme
	// IconThemesFolder is the folder the settings say a person's own icon themes are read from; ""
	// is the reader's own.
	IconThemesFolder string
	// KeyProfile names the profile of keys to start with, among those in KeymapsFolder; "" or one
	// not there starts with Coddy's own keys.
	KeyProfile string
	// KeymapsFolder is where the profiles of keys are kept; "" keeps them in the reader's own folder.
	KeymapsFolder string
	// ChooseFolder opens the system's folder chooser, as go-ui's window.ChooseFolder does, calling
	// chosen once, on another goroutine, with the folder or ""; it tells whether there is one. nil has none.
	ChooseFolder func(title, start string, chosen func(folder string)) bool
	// Tell hears of problems a person may want to know about while the window runs, such as an
	// icon's picture that cannot be read; nil leaves them untold.
	Tell func(problem error)
	// OnlyChanged hides the projects the development did not change, in the sidebar and the finder.
	OnlyChanged bool
	// Open names a file to open at the start, as "project/path/in/it".
	Open string
	// Find opens the finder at the start, searching the files' content for this text.
	Find string
	// Mode names the mode to start in; empty starts in the first.
	Mode string
	// Synchronous reads everything before the first frame instead of in the background: for
	// capturing a frame to a picture, where there is only one frame.
	Synchronous bool
	// Watcher hears changes on disk, so each project changed is read again; nil hears none, and
	// projects are read again on ⌘R only. The window closes it.
	Watcher watch.Watcher
	// ReadOnly stops editing: files are only read.
	ReadOnly bool
	// SidebarFolded starts with the sidebar folded away, the file taking the window's width.
	SidebarFolded bool
	// HidesStatus starts with git's status (how files changed) left out of the sidebar, outside
	// the review.
	HidesStatus bool
	// Servers are the language servers to run, found on the PATH: those of the plugins on.
	Servers []languageserver.Server
	// ServersWrote is the file that keeps what servers wrote in the repositories, in the reader's
	// own folder; "" keeps it only in memory.
	ServersWrote string
	// ServerData is the folder the servers keep their indexes in, one folder each; "" is the
	// reader's own folder. kotlin-lsp's take gigabytes: another disk may be better.
	ServerData string
	// DocumentMegabytes is how much memory the files read may keep, kept within the workspace's
	// least and most in whole steps; 0 keeps the default.
	DocumentMegabytes int
	// Plugins are the plugins installed, on or off; their actions are in the menu.
	Plugins []*plugins.Plugin
	// PluginsFolder is the folder plugins are installed in, which the settings open.
	PluginsFolder string

	// What Coddy knows of some languages beyond their table, given by main: language/jvm's, for
	// Java and Kotlin. Without it a project is a tree of its folders and no build is read.

	// Layouts are the kinds of project laid out as an IDE of their language shows them.
	Layouts []tree.Layout
	// Declarations read what a file declares under its own name, for the tree to show it by.
	Declarations tree.Declarations
	// Import helps the servers that import their projects' builds: a home of their own for the
	// build tool, its daemons, the models kept.
	Import fleet.ImportHelp
	// Libraries finds the source of what a server points to in a library, such as a class in a jar.
	Libraries navigation.Libraries
	// Mentions finds the probable uses of a name before the servers confirm them.
	Mentions usesearch.Mentions
}

// Window is the reader. Its fields are only touched on the goroutine that builds the interface;
// work done elsewhere runs as jobs whose results come back to it.
type Window struct {
	settings Settings
	// workspace is what is open: the folders, their projects and bases, the documents read
	workspace workspace.Workspace
	// projects opens and reads the projects, and keeps what is in sight of them
	projects projects
	work     *work.Queue
	// pluginMenu is what plugins add to the menu: their actions, and the pull requests to review
	pluginMenu pluginmenu.Menu

	sidebar  sidebar.Sidebar
	viewer   viewer.Viewer
	titleBar titlebar.Bar
	finder   finder.Finder
	// base chooses what the projects are compared against
	base baseChoice
	// keyboard is where the keyboard goes, which every pane reads and moves
	keyboard pane.Keyboard
	// opened is which file the viewer shows, for the other panes to mark
	opened pane.Opened
	// sidebarFold is whether the sidebar is folded away, following the keyboard
	sidebarFold fold

	// serversPanel is the status bar's servers button, its list and the servers panel
	serversPanel *servers.Panel
	// appearance is the themes the settings offer, those painting the window, and their pictures
	appearance theme.Appearance
	// plugins are the plugins installed, as the settings show and change them
	plugins plugincards.Installed
	tell    func(problem error)
	// settingsScreen shows the settings in place of the sidebar and the viewer, when open
	settingsScreen settings.Screen
	statusBar      statusbar.Bar
	// commands are every command, in the order keys are matched, with the keys of the profile chosen,
	// and the profiles of keys the settings change
	commands shortcut.Keymap
	// frame is the frame being built, for actions that use the clipboard or the whole screen
	frame *ui.Context
	// overlays are the dialogs drawn over the window: see overlaysOf
	overlays overlays
	// folder is a folder chosen in the sidebar, shown in the file's place
	folder chosenfolder.Folder
	// modes are the ways of looking at the workspace, in the rail's order; mode is the one on
	modes []mode.Mode
	mode  mode.Mode
	// ownPrefix starts the IDs of the actions the mode on declared ("review-"), made as it turns on
	ownPrefix string
	// powers are what the mode on can do besides what every mode does (turnOn); usesMode is the
	// mode that shows the uses of a name, if any, found once when the modes start
	powers   modePowers
	usesMode mode.UsesHolder
	// declarations reads what files declare for the sidebar; nil when no language says how
	declarations *declarations.Reader
	tap          *frame.Tap
	keys         frame.Keys
	// models are what each pane is given when it is made: the workspace, the work, the appearance,
	// the keys, the toast, the keyboard, the file open and the projects in sight
	models pane.Models
	// toast is the note at the bottom of the window
	toast pane.Toast
	// uses makes the lists of uses, checked place by place across projects, and navigator follows
	// the names of the file open
	uses      usesearch.Uses
	navigator *navigation.Navigator
	// waiting is the server a question waits for while it reads the projects, to say so
	waiting  navigation.Waiting
	themeSet bool
	// edits keeps the edits of the file open safe
	edits   edits
	servers *fleet.Fleet
}

// New makes a reader for these settings, with its modes in the rail's order, then the plugins':
// the first, on at the start unless the settings name another, and the others. Driver must be
// given to the window it runs in.
func New(chosen Settings, first mode.Mode, others ...mode.Mode) *Window {
	application := &Window{
		settings:    chosen,
		workspace:   workspace.New(chosen.Base, chosen.WorkingTree),
		work:        work.New(chosen.Synchronous, wake),
		tap:         &frame.Tap{},
		keyboard:    pane.Keyboard{ReadOnly: chosen.ReadOnly},
		sidebarFold: fold{folded: chosen.SidebarFolded},
		tell:        chosen.Tell,
	}
	if application.tell == nil {
		application.tell = func(error) {} // the problems go untold, as the settings ask
	}
	application.workspace.Documents.SetMegabytes(chosen.DocumentMegabytes)
	application.appearance = chosen.appearance(application.tell)
	application.plugins = plugincards.NewInstalled(chosen.Plugins, chosen.PluginsFolder, application.work, application.toast.Say, application.tell)
	shareModels(application)
	startProjects(application, chosen)
	makePanes(application, chosen)
	application.startModes(append([]mode.Mode{first}, others...), chosen.Mode)
	application.settingsScreen = settings.New(application.models, &application.commands, func() []keymap.Section { return keySections(&application.commands) }, &application.plugins)
	if chosen.Synchronous {
		application.viewer.Editing.ColourPause = 0 // one frame, or a test: colour at once
		application.viewer.HoverPause = 0
	}
	openAtStart(application, chosen)
	return application
}

// shareModels makes the models every pane is given: what the window holds, and the answers about
// the keyboard and the file open that only the window can give.
func shareModels(application *Window) {
	application.models = pane.Models{Workspace: &application.workspace, Work: application.work, Appearance: &application.appearance,
		Keys: &application.keys, Toast: &application.toast, Keyboard: &application.keyboard, Opened: &application.opened, Projects: &application.projects}
	application.opened = pane.Opened{Unsaved: func() bool { return application.viewer.Editing.Unsaved() },
		Shown: func() (workspace.FileReference, bool) {
			return application.viewer.Reference, application.viewer.IsOpen()
		}}
	application.keyboard.Covered = func() bool { return application.settingsScreen.Open || application.overlays.anyOpen() }
	application.keyboard.Binding = func(id string) shortcut.Binding { return bindingOf(&application.commands, id) }
}

// startProjects makes the language servers and what opens and reads the projects, with the
// dialog that chooses their base.
func startProjects(application *Window, chosen Settings) {
	written := serverfiles.Open(chosen.ServersWrote)
	application.servers = fleet.New(fleet.Settings{Table: chosen.Servers, Written: written, Data: chosen.ServerData, Import: chosen.Import},
		fleet.Models{Workspace: &application.workspace, InSight: func(project *project.Project) bool { return !application.projects.Hidden(project) }, Toast: application.toast.Say}, application.work, wake)
	application.projects = projects{workspace: &application.workspace, work: application.work, servers: application.servers,
		serversWrote: written, marked: plugins.VersionControls(chosen.Plugins), sidebar: &application.sidebar, finder: &application.finder,
		folder: &application.folder, viewer: &application.viewer, edits: &application.edits, toast: &application.toast, keyboard: &application.keyboard,
		chooseFolder: chosen.ChooseFolder, reopen: application.OpenFile, usesMode: &application.usesMode}
	if chosen.Watcher != nil {
		application.projects.watching.watcher = chosen.Watcher
		application.projects.listen()
	}
	application.base = baseChoice{workspace: &application.workspace, refresh: application.projects.refresh, refreshAll: application.projects.refreshAll, relist: application.projects.changed}
}

// makePanes makes the panes and the dialogs over them, each with the models and the parts of the
// window it works with.
func makePanes(application *Window, chosen Settings) {
	application.finder = finder.New(application.models, &application.projects.files.candidates)
	application.pluginMenu = pluginmenu.New(application.models, application, &application.viewer, chosen.Plugins)
	application.serversPanel = servers.New(application.models, application.servers)
	application.overlays = overlaysOf(application)
	application.uses = usesearch.NewUses(application, application.models, application.servers, &application.viewer, &application.waiting)
	application.uses.Libraries, application.uses.Mentions = chosen.Libraries, chosen.Mentions
	application.navigator = navigation.NewNavigator(application, application.models, &application.viewer, application.servers, chosen.Libraries,
		application.uses.FindUses, &application.waiting)
	application.sidebar = newSidebar(chosen, application.models)
	application.sidebar.LeftOuter = application.serversPanel
	if chosen.Declarations != nil {
		application.declarations = declarations.New(chosen.Declarations, &application.workspace, application.work)
		application.sidebar.Declarations = application.declarations
	}
	application.viewer = viewer.New(application.models) // before the modes: the one on gives it its page
	application.viewer.Navigator = application.navigator
	application.viewer.StatusShown = application.sidebar.ShowsStatus
	application.edits = edits{viewer: &application.viewer, workspace: &application.workspace, toast: &application.toast,
		readOnly: &application.keyboard.ReadOnly, readOnlyHint: func() string { return application.keyboard.Binding("read-only").Hint() },
		refresh: application.projects.refresh, reopen: application.OpenFile}
	application.titleBar = titlebar.New(application.models, &application.viewer)
	application.titleBar.MenuItems = application.pluginMenu.BuildItems
}

// openAtStart opens the folders the settings name, then the file, and the finder on the text to
// find, when they name one.
func openAtStart(application *Window, chosen Settings) {
	application.projects.open(chosen.Folders)
	if chosen.Open != "" {
		application.openByLabel(chosen.Open)
	}
	if chosen.Find != "" {
		application.finder.Show(finder.ContentScope)
		application.finder.Query = chosen.Find
	}
}

// Driver is what lets the reader see the keys: give it to window.Options.Driver.
func (application *Window) Driver() uidrive.Driver { return application.tap }

// Closed tells the reader its window has closed, so work still running does not wake it, and
// stops the language servers and the plugins.
func (application *Window) Closed() {
	windowOpen.Store(false)
	application.projects.stopWatching()
	application.servers.Stop()
	application.plugins.Stop()
}

// RestartAsked tells whether the window was closed to start again, for the program to do so.
func (application *Window) RestartAsked() bool { return application.plugins.RestartAsked() }

// windowOpen is set from the window's first frame until it closes: only then can it be woken.
// Work that ends before the first frame needs no waking, as that frame takes its result.
var windowOpen atomic.Bool

// wake asks the window for a frame, when there is a window to ask.
func wake() {
	if !windowOpen.Load() {
		return
	}
	defer func() {
		// TODO(akrck02): go-renderer's Wake panics once GLFW is terminated; fix it there and drop
		// this recover. The window closed between the check and the call: there is nothing to wake.
		_ = recover() // see the TODO above
	}()
	platform.Wake()
}
