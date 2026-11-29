// Coddy is a code reader for developments that change many repositories at once: it shows what
// each one changed against its base branch.
//
//	coddy [-base origin/master] [-committed] [-light] [folder …]
//
// Each folder is a repository or a folder of repositories; with none, last time's are opened.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/akrck02/coddy/editor/internal/configuration"
	"github.com/akrck02/coddy/editor/internal/language/jvm"
	"github.com/akrck02/coddy/editor/internal/language/jvm/gradle"
	"github.com/akrck02/coddy/editor/internal/language/jvm/maven"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/project/builds"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/mode/files"
	"github.com/akrck02/coddy/editor/internal/ui/mode/pluginmode"
	"github.com/akrck02/coddy/editor/internal/ui/mode/review"
	"github.com/akrck02/coddy/editor/internal/ui/mode/uses"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/theme/icontheme"
	"github.com/akrck02/coddy/editor/internal/ui/window"
	"github.com/akrck02/go-renderer/opengl/overlay"
	ui "github.com/akrck02/go-ui"
	platform "github.com/akrck02/go-ui/window"
	"golang.org/x/image/font/gofont/gomono"
)

const (
	documentsPreference   = "document-cache"
	foldersPreference     = "folders"
	iconThemePreference   = "icon-theme"
	keyProfilePreference  = "key-profile"
	onlyChangedPreference = "only-changed"
	pluginsOffPreference  = "plugins-off"
	readOnlyPreference    = "read-only"
	serverDataPreference  = "server-data"
	sidebarPreference     = "sidebar-folded"
	statusPreference      = "hides-status"
	themePreference       = "theme"
)

// jvmBuilds are the build systems of Java and Kotlin, whose builds the uses mode reads.
var jvmBuilds = []builds.Reader{gradle.Builds, maven.Builds}

func main() {
	if config, err := os.UserConfigDir(); err == nil {
		moveOldDataFolder(filepath.Join(config, "code-review"), configuration.Path(""))
	}
	options := platform.Options{Title: "Coddy", MinWidth: 900, MinHeight: 520}
	options.RegisterFlags(flag.CommandLine)
	asked := registerFlags()
	flag.Parse()
	options.Fonts = systemFonts(*asked.codeFont)
	settings := settingsOf(asked, options)
	modes := []mode.Mode{files.New(), review.New(review.DefaultReviewedPath()), uses.New(jvmBuilds)}
	reader, err := window.New(settings, append(modes, pluginmode.Modes(settings.Plugins)...)...)
	if err != nil {
		log.Fatal(err)
	}
	run(options, reader)
}

type commandLine struct {
	base, open, find, codeFont               *string
	committed, light, reviewing, allProjects *bool
	readOnly                                 *bool
	serverData, serverMemory                 *string
	keepIndexes                              *int
}

func registerFlags() commandLine {
	asked := commandLine{
		base:        flag.String("base", "", "compare every project against this branch, tag or commit (default: each one's main or master)"),
		committed:   flag.Bool("committed", false, "compare the last commit only, leaving out changes not committed yet"),
		light:       flag.Bool("light", false, "start in the light theme, One Light (the theme is chosen in the settings otherwise, and remembered)"),
		open:        flag.String("open", "", "open this file at the start, as project/path/in/it"),
		find:        flag.String("find", "", "open the finder at the start, searching the files' content for this text"),
		reviewing:   flag.Bool("review", false, "start in the review mode: the changed files, as diffs"),
		codeFont:    flag.String("code-font", "", "a TrueType file to read the code in (default: the system's, else Go Mono)"),
		allProjects: flag.Bool("all", false, "show every project, even if only the changes were shown last time"),
		readOnly:    flag.Bool("read-only", false, "start read-only: files are only read, not edited (the choice is remembered otherwise)"),
		serverData: flag.String("server-data", "", "keep the language servers' indexes in this folder, another disk say "+
			"(default: the reader's own folder; the choice is remembered)"),
		serverMemory: flag.String("server-memory", "2g", "the most memory each Java language server may take (jdtls, kotlin-lsp)"),
		keepIndexes:  flag.Int("keep-indexes", 1, "how many of kotlin-lsp's indexes to keep, one per set of projects, about 5 GB each"),
	}
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: coddy [flags] [repository or folder of repositories …]")
		flag.PrintDefaults()
	}
	return asked
}

// settingsOf is how the reader starts: the folders named, else last time's, and the flags.
func settingsOf(asked commandLine, options platform.Options) window.Settings {
	folders := absolutes(flag.Args())
	if len(folders) == 0 {
		if remembered, found := platform.Preference(foldersPreference); found && remembered != "" {
			folders = existing(strings.Split(remembered, "\n"))
		}
	}
	installed := pluginsFor(options.CapturePath)
	return window.Settings{
		Folders:          folders,
		Base:             *asked.base,
		WorkingTree:      !*asked.committed,
		Theme:            themeName(*asked.light),
		Dark:             options.Dark || !*asked.light,
		Themes:           themes(),
		ThemesFolder:     theme.Folder(),
		IconTheme:        rememberedText(iconThemePreference),
		KeyProfile:       rememberedText(keyProfilePreference),
		ChooseFolder:     platform.ChooseFolder,
		IconThemes:       iconThemes(),
		IconThemesFolder: icontheme.Folder(),
		Tell:             func(problem error) { log.Printf("icon theme %v", problem) },
		OnlyChanged:      onlyChanged(*asked.allProjects),
		Open:             *asked.open,
		Find:             *asked.find,
		Mode:             startMode(*asked.reviewing),
		Synchronous:      options.CapturePath != "",
		ReadOnly:         readOnly(*asked.readOnly),
		// a capture shows the sidebar, whatever was left last time
		SidebarFolded:     options.CapturePath == "" && remembered(sidebarPreference),
		HidesStatus:       remembered(statusPreference),
		Servers:           serversFor(options.CapturePath, *asked.serverMemory, *asked.keepIndexes, installed),
		ServersWrote:      serverfiles.DefaultPath(),
		ServerData:        serverData(*asked.serverData),
		DocumentMegabytes: rememberedNumber(documentsPreference),
		Plugins:           installed,
		PluginsFolder:     plugins.DefaultFolder(),
		Layouts:           []tree.Layout{jvm.Layout},
		Declarations:      jvm.Declarations,
		BuildReaders:      jvmBuilds,
		Import:            fleet.ImportHelp{Tool: "Gradle", Home: gradle.Help, Builds: gradle.Help, Parts: jvm.KotlinModels},
		Libraries:         jvm.Jars,
		Mentions:          jvm.Imports,
	}
}

// pluginsFor are the built-in and installed plugins; only the built-in ones for a capture, which
// should start no program.
func pluginsFor(capturePath string) []*plugins.Plugin {
	off := strings.Split(rememberedText(pluginsOffPreference), "\n")
	if capturePath != "" {
		return plugins.BuiltIn(off)
	}
	return append(plugins.BuiltIn(off), plugins.Find(plugins.DefaultFolder(), off)...)
}

// pluginsOff are the names of the plugins turned off, so one installed later starts on.
func pluginsOff(installed []*plugins.Plugin) string {
	var names []string
	for _, plugin := range installed {
		if !plugin.On {
			names = append(names, plugin.Name)
		}
	}
	return strings.Join(names, "\n")
}

// serversFor are the ready plugins' language servers, with the memory and indexes the flags ask
// for; none for a capture, which should start no program.
func serversFor(capturePath, memory string, keep int, installed []*plugins.Plugin) []languageserver.Server {
	servers := []languageserver.Server{}
	if capturePath != "" {
		return servers
	}
	for _, plugin := range installed {
		if server, found := plugin.Server(); plugin.Ready() && found {
			servers = append(servers, server)
		}
	}
	for index := range servers {
		if servers[index].Memory.Most != "" && memory != "" {
			servers[index].Memory.Most = memory
		}
		if servers[index].Index.Folder != "" && keep > 0 {
			servers[index].Index.Keep = keep
		}
	}
	return servers
}

// run shows the window until it is closed, then keeps the preferences for the next time.
func run(options platform.Options, reader *window.Window) {
	options.Driver = reader.Driver()
	options.Hidden = func() {
		reader.Closed()
		chosen := reader.Preferences()
		keepPreference(onlyChangedPreference, fmt.Sprint(chosen.OnlyChanged))
		keepPreference(readOnlyPreference, fmt.Sprint(chosen.ReadOnly))
		keepPreference(sidebarPreference, fmt.Sprint(chosen.SidebarFolded))
		keepPreference(statusPreference, fmt.Sprint(chosen.HidesStatus))
		keepPreference(themePreference, chosen.Theme)
		keepPreference(iconThemePreference, chosen.IconTheme)
		keepPreference(keyProfilePreference, chosen.KeyProfile)
		keepPreference(documentsPreference, strconv.Itoa(chosen.DocumentMegabytes))
		keepPreference(foldersPreference, strings.Join(chosen.Folders, "\n"))
		keepPreference(pluginsOffPreference, pluginsOff(chosen.Plugins))
	}
	if err := platform.Run(options, func(context *ui.Context) { reader.Build(context) }); err != nil {
		log.Fatal(err)
	}
	if reader.RestartAsked() {
		startAgain()
	}
}

// startAgain starts Coddy again with the same arguments: a new process rather than an exec, so it
// works the same on every system.
func startAgain() {
	program, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	again := exec.Command(program, os.Args[1:]...)
	again.Stdin, again.Stdout, again.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := again.Start(); err != nil {
		log.Fatal(err)
	}
}

// onlyChanged tells whether to start showing only the projects with changes, as chosen last time.
func onlyChanged(allProjects bool) bool {
	if allProjects {
		return false
	}
	remembered, _ := platform.Preference(onlyChangedPreference)
	return rememberedOnlyChanged(remembered)
}

// rememberedOnlyChanged is false unless "true" was kept, so a first start shows every project.
func rememberedOnlyChanged(remembered string) bool { return remembered == "true" }

// themeName is the theme to start in: One Light for -light, else last time's; "" leaves it to the
// reader.
func themeName(light bool) string {
	if light {
		return theme.DefaultLight
	}
	remembered, _ := platform.Preference(themePreference)
	return remembered
}

// themes are the built-in themes and those of the themes folder; a file that cannot be read is
// logged and left out.
func themes() []theme.Theme {
	found, problems := theme.Load(theme.Folder())
	for _, problem := range problems {
		log.Printf("theme %v", problem)
	}
	return found
}

// iconThemes are the icon themes of the reader's folder and of Zed's; a file that cannot be read
// is logged and left out.
func iconThemes() []icontheme.Theme {
	found, problems := icontheme.Load(icontheme.Folder(), icontheme.ZedExtensionsFolder())
	for _, problem := range problems {
		log.Printf("icon theme %v", problem)
	}
	return found
}

func rememberedText(name string) string {
	remembered, _ := platform.Preference(name)
	return remembered
}

// rememberedNumber is a preference kept as a number; 0 when it is missing or not a number.
func rememberedNumber(name string) int {
	number, err := strconv.Atoi(rememberedText(name))
	if err != nil {
		return 0 // missing or written by hand: the caller's default holds
	}
	return number
}

// keepPreference keeps a preference; a failure is only logged, as the window works without it.
func keepPreference(name, value string) {
	if err := platform.KeepPreference(name, value); err != nil {
		log.Printf("preference %s: %v", name, err)
	}
}

// serverData is the folder for the servers' indexes: -server-data's, kept, else last time's; ""
// is the reader's own folder.
func serverData(asked string) string {
	if asked != "" {
		absolute, err := filepath.Abs(asked)
		if err == nil {
			keepPreference(serverDataPreference, absolute)
			return absolute
		}
	}
	remembered, _ := platform.Preference(serverDataPreference)
	return remembered
}

func remembered(preference string) bool {
	value, found := platform.Preference(preference)
	return found && value == "true"
}

// readOnly tells whether to start read-only: when -read-only asks, or it was chosen last time.
func readOnly(asked bool) bool {
	remembered, found := platform.Preference(readOnlyPreference)
	return asked || (found && remembered == "true")
}

// systemFonts are the system's interface and code fonts, the code in the face asked for, if any.
func systemFonts(codeFont string) overlay.Fonts {
	// without a system font the Go fonts stay, so the reader works anywhere
	fonts, _ := overlay.SystemFonts()
	fonts.Mono = monospaced(codeFont, fonts.Mono)
	return fonts
}

// monospaced is the code's face: the one asked for, else the system's, else Go Mono
// (go-renderer's own monospaced face is bold).
func monospaced(asked string, system []byte) []byte {
	if asked != "" {
		content, err := os.ReadFile(asked)
		if err == nil {
			return content
		}
		log.Printf("cannot read %s: the code is drawn in the system's face", asked)
	}
	if system != nil {
		return system
	}
	return gomono.TTF
}

// absolutes makes the folders full paths, so "." is found again when the reader starts elsewhere.
func absolutes(folders []string) []string {
	full := make([]string, 0, len(folders))
	for _, folder := range folders {
		if absolute, err := filepath.Abs(folder); err == nil {
			folder = absolute
		}
		full = append(full, folder)
	}
	return full
}

func existing(folders []string) []string {
	var found []string
	for _, folder := range folders {
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			found = append(found, folder)
		}
	}
	return found
}

// startMode is the mode to start in: the review mode when asked for, else the first.
func startMode(reviewing bool) string {
	if reviewing {
		return "Review"
	}
	return ""
}
