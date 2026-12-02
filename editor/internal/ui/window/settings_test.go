package window

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut/keyprofile"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/theme/icontheme"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

func TestTheSettingsChooseTheThemeAndPaintTheWindowInIt(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go", ReadOnly: true})
	window := newWindow(test, application)
	if application.Preferences().Theme != theme.DefaultLight {
		test.Fatalf("with no theme chosen and not dark, the reader starts in %q, want %q", application.Preferences().Theme, theme.DefaultLight)
	}
	if err := window.Click("Settings (⌘,)"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	if !application.settingsScreen.Open || hasButton(window, "lamp.go") {
		test.Fatal("the rail's button does not show the settings in place of the file")
	}
	if err := window.Click("Dark Modern"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	if application.Preferences().Theme != "Dark Modern" {
		test.Fatalf("after choosing Dark Modern the theme is %q", application.Preferences().Theme)
	}
	if application.appearance.Look().Editor != theme.Find(application.appearance.Themes(), "Dark Modern", true).Look.Editor {
		test.Error("the window is not painted in Dark Modern")
	}
	if err := window.Click("Keys"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	if application.settingsScreen.Section != settings.Keys {
		test.Error("the list of sections does not show the keys")
	}
	press(window, input.KeyEscape)
	if application.settingsScreen.Open {
		test.Error("Esc leaves the settings open")
	}
}

func TestTheThemeChosenLastTimeIsTheOneTheReaderStartsIn(test *testing.T) {
	application := newReader(Settings{Synchronous: true, Theme: "IntelliJ Light"})
	if application.Preferences().Theme != "IntelliJ Light" || application.appearance.Look().Editor != theme.Find(application.appearance.Themes(), "IntelliJ Light", false).Look.Editor {
		test.Errorf("the reader starts in %q", application.Preferences().Theme)
	}
	gone := newReader(Settings{Synchronous: true, Theme: "A theme deleted since", Dark: false})
	if gone.Preferences().Theme != theme.DefaultLight {
		test.Errorf("with its theme gone, the reader starts in %q, want %q", gone.Preferences().Theme, theme.DefaultLight)
	}
}

func TestInTheDarkTheReaderStartsInIntelliJDark(test *testing.T) {
	application := newReader(Settings{Synchronous: true, Dark: true})
	if application.Preferences().Theme != "IntelliJ Dark" {
		test.Errorf("with no theme chosen and dark, the reader starts in %q, not IntelliJ Dark", application.Preferences().Theme)
	}
}

// The rail marks no mode while the settings show; choosing one, even the mode on, leaves them.
func TestChoosingAModeLeavesTheSettings(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true})
	window := newWindow(test, application)
	review := "Review (2): only the changed files, as diffs, marked as viewed one by one"
	// the first time from the files mode, the second from the review, already on
	for range 2 {
		application.settingsScreen.Toggle(settings.Appearance)
		window.Frames(2)
		if err := window.Click(review); err != nil {
			test.Fatal(err)
		}
		window.Frames(2)
		if application.settingsScreen.Open || application.mode.Name() != "Review" {
			test.Errorf("choosing the review leaves the settings open (%v) or the mode %s", application.settingsScreen.Open, application.mode.Name())
		}
	}
}

// harbourIconThemes are the made-up icon themes of the theme package's tests.
func harbourIconThemes(test *testing.T) []icontheme.Theme {
	test.Helper()
	themes, problems := icontheme.Load(filepath.Join("..", "theme", "icontheme", "testdata"))
	if len(themes) != 1 || len(problems) != 0 {
		test.Fatalf("the made-up icon themes read into %d themes, %v", len(themes), problems)
	}
	return themes
}

func TestChoosingAnIconThemePaintsTheSidebarWithIt(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true,
		IconThemes: harbourIconThemes(test)})
	window := newWindow(test, application)
	if application.Preferences().IconTheme != "" || drawnPictures(window) != 0 {
		test.Fatalf("with none chosen the reader starts in the icon theme %q, with pictures", application.Preferences().IconTheme)
	}
	if err := window.Click("Settings (⌘,)"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	scrollTo(test, window, "One Dark", "File icons: Harbour")
	if err := window.Click("File icons: Harbour"); err != nil {
		test.Fatal(err)
	}
	press(window, input.KeyEscape)
	window.Frames(2)
	if application.Preferences().IconTheme != "Harbour" || drawnPictures(window) == 0 {
		test.Errorf("after choosing Harbour the icon theme is %q and the sidebar draws %d pictures", application.Preferences().IconTheme, drawnPictures(window))
	}
	reopened := newReader(Settings{Folders: application.Preferences().Folders, Synchronous: true, IconThemes: harbourIconThemes(test), IconTheme: "Harbour"})
	if reopened.Preferences().IconTheme != "Harbour" {
		test.Errorf("the icon theme chosen is not taken back: %q", reopened.Preferences().IconTheme)
	}
}

// scrollTo turns the wheel over an element until another, further down the page, shows.
func scrollTo(test *testing.T, window *uitest.Window, over, wanted string) {
	test.Helper()
	for turns := 0; turns < 40; turns++ {
		if found, err := window.Element(wanted); err == nil && found.Visible {
			return
		}
		if err := window.Scroll(over, -3); err != nil {
			test.Fatal(err)
		}
	}
	test.Fatalf("%q does not show however far the page is scrolled", wanted)
}

// drawnPictures counts the pictures the last frame drew: the icon theme's icons.
func drawnPictures(window interface{ DrawList() *draw2d.List }) int {
	count := 0
	for _, command := range window.DrawList().Commands {
		if command.Kind == draw2d.ImageKind {
			count++
		}
	}
	return count
}

func TestANameTooLongForItsCardEndsInAnEllipsis(test *testing.T) {
	icons := harbourIconThemes(test)
	long := "Harbour at night, with every lamp along the pier lit"
	icons[0].Name = long
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true, IconThemes: icons})
	window := newWindow(test, application)
	if err := window.Click("Settings (⌘,)"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	scrollTo(test, window, "One Dark", "File icons: "+long)
	for turns := 0; turns < 10; turns++ { // to the page's end, so the card shows whole
		if err := window.Scroll("File icons: "+long, -3); err != nil {
			test.Fatal(err)
		}
	}
	card, err := window.Element("File icons: " + long)
	if err != nil {
		test.Fatal(err)
	}
	name := ""
	for _, command := range window.DrawList().Commands {
		if command.Kind == draw2d.TextKind && strings.HasPrefix(command.Text, "Harbour") {
			name = command.Text
		}
	}
	if name == long || !strings.HasSuffix(name, "…") {
		test.Errorf("the name is drawn as %q, past its card %v", name, card.Rect)
	}
}

func TestChoosingABudgetInTheSettingsChangesTheCacheAndIsRemembered(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go"})
	window := newWindow(test, application)
	if application.Preferences().DocumentMegabytes != workspace.DefaultDocumentMegabytes {
		test.Fatalf("with no budget chosen the files may keep %d MB, want %d", application.Preferences().DocumentMegabytes, workspace.DefaultDocumentMegabytes)
	}
	if err := window.Click("Settings (⌘,)"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	if err := window.Click("Memory"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	slider, err := window.Element("Memory for the files kept")
	if err != nil {
		test.Fatal(err)
	}
	window.ClickAt(slider.Rect.X+slider.Rect.Width-1, slider.Rect.Y+slider.Rect.Height/2) // the far end: the most
	window.Frames(2)
	if application.Preferences().DocumentMegabytes != workspace.DocumentMegabytesMost {
		test.Fatalf("after sliding to the end the files may keep %d MB, want %d", application.Preferences().DocumentMegabytes, workspace.DocumentMegabytesMost)
	}
	if documents, _ := application.workspace.Documents.Use(); documents == 0 {
		test.Error("the file open is not kept")
	}
	reopened := newReader(Settings{Synchronous: true, DocumentMegabytes: application.workspace.Documents.Megabytes()})
	if reopened.Preferences().DocumentMegabytes != workspace.DocumentMegabytesMost {
		test.Errorf("the reader started with the budget kept starts with %d MB, want %d", reopened.Preferences().DocumentMegabytes, workspace.DocumentMegabytesMost)
	}
}

// Dragging the slider down and back up must forget no file.
func TestTheMemoryForFilesIsChosenWhenTheSliderIsLetGo(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, Open: "lighthouse/src/lamp.go"})
	window := newWindow(test, application)
	application.settingsScreen.Toggle(settings.Memory)
	window.Frames(2)
	slider, err := window.Element("Memory for the files kept")
	if err != nil {
		test.Fatal(err)
	}
	middle := slider.Rect.Y + slider.Rect.Height/2
	window.MoveTo(slider.Rect.X+slider.Rect.Width-1, middle)
	window.Press()
	window.Frames(2)
	if application.Preferences().DocumentMegabytes != workspace.DefaultDocumentMegabytes {
		test.Fatalf("while the slider is held the files may keep %d MB, want the %d in use", application.Preferences().DocumentMegabytes, workspace.DefaultDocumentMegabytes)
	}
	window.Release()
	window.Frames(2)
	if application.Preferences().DocumentMegabytes != workspace.DocumentMegabytesMost {
		test.Errorf("once the slider is let go the files may keep %d MB, want %d", application.Preferences().DocumentMegabytes, workspace.DocumentMegabytesMost)
	}
}

// The button that closes the settings names the key of the profile chosen, which closes them too.
func TestTheButtonThatClosesTheSettingsNamesTheProfilesKey(test *testing.T) {
	folder := test.TempDir()
	if err := keyprofile.Save(folder, keyprofile.Profile{Name: "Harbour", Keys: map[string][]string{"close-settings": {"Alt+W"}}}); err != nil {
		test.Fatal(err)
	}
	application := newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, ReadOnly: true,
		KeymapsFolder: folder, KeyProfile: "Harbour"})
	window := newWindow(test, application)
	if err := window.Click("Settings (⌘,)"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	if !hasButton(window, "Close the settings (⌥W)") {
		test.Fatalf("the close button does not name ⌥W: %v", window.Texts())
	}
	press(window, input.KeyW, input.KeyAlt)
	if application.settingsScreen.Open {
		test.Error("⌥W, the profile's key, leaves the settings open")
	}
}
