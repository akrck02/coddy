package window

import (
	"errors"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/input"
)

// A profile names each command by its id: two commands with one id would share their keys.
func TestEveryCommandHasAnIdOfItsOwn(test *testing.T) {
	application, _ := readerOfUses(test)
	seen := map[string]string{}
	for _, each := range application.allCommands() {
		if each.ID == "" {
			test.Errorf("%q has no id", each.Description)
		}
		if other, taken := seen[each.ID]; taken {
			test.Errorf("%q and %q share the id %q", each.Description, other, each.ID)
		}
		seen[each.ID] = each.Description
	}
}

// folderChooser stands in for the system's folder chooser: it counts how often it was opened, and
// answers with a folder, "" for none.
type folderChooser struct {
	opened int
	start  string
	answer string
}

func (chooser *folderChooser) choose(title, start string, chosen func(folder string)) bool {
	chooser.opened++
	chooser.start = start
	chosen(chooser.answer)
	return true
}

// keysReader is a reader whose profiles of keys are kept in a folder of the test, with a profile
// chosen in which Alt+O opens the folder chooser in place of ⌘O.
func keysReader(test *testing.T) (*Window, *folderChooser) {
	test.Helper()
	folder := test.TempDir()
	if err := shortcut.Save(folder, shortcut.Profile{Name: "Harbour", Keys: map[string][]string{"open-folder": {"Alt+O"}}}); err != nil {
		test.Fatal(err)
	}
	chooser := &folderChooser{}
	return newReader(Settings{Folders: []string{makeRepository(test)}, Synchronous: true, KeymapsFolder: folder, KeyProfile: "Harbour",
		ChooseFolder: chooser.choose}), chooser
}

func TestTheKeysOfTheProfileChosenRunTheCommands(test *testing.T) {
	application, chooser := keysReader(test)
	window := newWindow(test, application)
	press(window, input.KeyO, input.KeySuper)
	if chooser.opened != 0 {
		test.Error("⌘O, Coddy's key, opened the chooser in a profile that changed it")
	}
	press(window, input.KeyO, input.KeyAlt)
	if chooser.opened != 1 {
		test.Error("⌥O, the profile's key, did not open the chooser")
	}
}

func TestCoddysOwnKeysComeBackWhenItsProfileIsChosen(test *testing.T) {
	application, chooser := keysReader(test)
	window := newWindow(test, application)
	application.ChooseKeyProfile(shortcut.BuiltIn)
	press(window, input.KeyO, input.KeySuper)
	if chooser.opened != 1 {
		test.Error("⌘O did not open the chooser with Coddy's own keys")
	}
}

// A key given to one command is taken from the one that had it, so no key runs two.
func TestAKeyGivenToACommandIsTakenFromTheOneThatHadIt(test *testing.T) {
	application, _ := keysReader(test)
	newWindow(test, application)
	command := pressOf(test, "Command+F")
	if conflict := application.KeyConflict("find-text", command); conflict == "" {
		test.Fatal("⌘F, the search in a project, is told as free")
	}
	if err := application.SetKey("find-text", 0, command); err != nil {
		test.Fatal(err)
	}
	if inProject, _ := application.commandOf("find-text-in-project"); len(inProject.Keys) != 0 {
		test.Errorf("the search in a project keeps %v after ⌘F went to the search in every project", labels(inProject.Keys))
	}
	if found, _ := application.commandOf("find-text"); len(found.Keys) != 1 || shortcut.Label(found.Keys[0]) != "⌘F" {
		test.Errorf("the search in every project has %v, want ⌘F", labels(found.Keys))
	}
}

func TestAKeyThatWouldTypeIsRefused(test *testing.T) {
	application, _ := keysReader(test)
	newWindow(test, application)
	if err := application.SetKey("find-text", 0, pressOf(test, "Shift+F")); !errors.Is(err, shortcut.NotAChord) {
		test.Errorf("⇧F gave %v, want %v", err, shortcut.NotAChord)
	}
}

func TestCoddysOwnKeysCannotChange(test *testing.T) {
	application, _ := keysReader(test)
	newWindow(test, application)
	application.ChooseKeyProfile(shortcut.BuiltIn)
	if err := application.SetKey("find-text", 0, pressOf(test, "Alt+F")); err == nil {
		test.Error("a key of Coddy's own profile changed")
	}
}

func TestANewProfileIsACopyOfTheOneChosenAndIsKept(test *testing.T) {
	application, _ := keysReader(test)
	newWindow(test, application)
	if err := application.NewKeyProfile("Lagoon"); err != nil {
		test.Fatal(err)
	}
	profiles, _ := shortcut.Load(application.keymapsFolder())
	if len(profiles) != 2 || application.KeyProfile() != "Lagoon" {
		test.Fatalf("profiles %v, chosen %q", profiles, application.KeyProfile())
	}
	if open, _ := application.commandOf("open-folder"); len(open.Keys) != 1 || shortcut.Label(open.Keys[0]) != "⌥O" {
		test.Errorf("the copy opens a folder with %v, want ⌥O", labels(open.Keys))
	}
	if err := application.RemoveKeyProfile(); err != nil {
		test.Fatal(err)
	}
	if profiles, _ := shortcut.Load(application.keymapsFolder()); len(profiles) != 1 || application.KeyProfile() != shortcut.BuiltIn {
		test.Errorf("after deleting it: profiles %v, chosen %q", profiles, application.KeyProfile())
	}
}

// Click, then press: the keys screen records the chord pressed as the command's key, and the
// window runs none of its commands meanwhile.
func TestAKeyClickedOnTheKeysScreenTakesTheChordPressedNext(test *testing.T) {
	application, chooser := keysReader(test)
	window := newWindow(test, application)
	press(window, input.KeyF1)
	if err := window.Click("Change ⌥O"); err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	press(window, input.KeyK, input.KeyAlt)
	if open, _ := application.commandOf("open-folder"); len(open.Keys) != 1 || shortcut.Label(open.Keys[0]) != "⌥K" {
		test.Errorf("opening a folder has %v, want ⌥K", labels(open.Keys))
	}
	if chooser.opened != 0 {
		test.Error("the keys pressed while recording ran a command")
	}
}

func TestTheKeysScreenListsTheActionsByTopic(test *testing.T) {
	application, _ := keysReader(test)
	newWindow(test, application)
	titles := map[string]bool{}
	for _, section := range application.KeySections() {
		titles[section.Title] = len(section.Rows) > 0
	}
	for _, title := range []string{"Projects and files", "Finding", "Changes and review", "Code", "Editing", "View", "Window", "Modes"} {
		if !titles[title] {
			test.Errorf("no action is listed under %q", title)
		}
	}
	var changed []settings.KeyRow
	for _, section := range application.KeySections() {
		for _, row := range section.Rows {
			if row.Changed {
				changed = append(changed, row)
			}
		}
	}
	if len(changed) != 1 || changed[0].ID != "open-folder" {
		test.Errorf("the rows told as changed are %v, want only open-folder", changed)
	}
}

// pressOf reads a chord written as a profile writes it.
func pressOf(test *testing.T, text string) shortcut.Press {
	test.Helper()
	press, err := shortcut.Parse(text)
	if err != nil {
		test.Fatal(err)
	}
	return press
}

// The editor's keys are actions like the window's: a profile changes them, and the key they had
// does what it did no more.
func TestAProfileChangesAKeyOfTheEditorLikeAnyOther(test *testing.T) {
	keymaps := test.TempDir()
	if err := shortcut.Save(keymaps, shortcut.Profile{Name: "Harbour", Keys: map[string][]string{"delete-before": {"Alt+D"}}}); err != nil {
		test.Fatal(err)
	}
	folder := makeRepository(test)
	addLongRepository(test, folder)
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true, Open: "tides/coast.txt",
		KeymapsFolder: keymaps, KeyProfile: "Harbour"})
	window := newWindow(test, application)
	application.focus = viewerPane
	application.viewer.SetMode(viewer.FileView)
	window.Type("ab")
	window.Frames(2)
	start := application.viewer.Edit.Text()
	if !strings.HasPrefix(start, "ab") {
		test.Fatalf("typing ab in the file gave %q", firstLine(start))
	}
	press(window, input.KeyD, input.KeyAlt)
	if text := application.viewer.Edit.Text(); text != strings.Replace(start, "ab", "a", 1) {
		test.Fatalf("⌥D, the profile's key to delete, left %q", firstLine(text))
	}
	press(window, input.KeyBackspace)
	if text := application.viewer.Edit.Text(); !strings.HasPrefix(text, "a") {
		test.Errorf("Backspace, a key the profile took away, still deleted: %q", firstLine(text))
	}
}

// firstLine is a text's first line, to show in a test's message.
func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}
