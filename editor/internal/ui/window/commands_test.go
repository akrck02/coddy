package window

import (
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

// overlaps tells whether two places can have the keyboard at once: anywhere overlaps every place.
func overlaps(first, second place) bool {
	return first == second || first == anywhere || second == anywhere
}

// sameKeys tells whether two key presses are the same keys, so one would hide the other.
func sameKeys(first, second shortcut.Press) bool {
	return first.Key == second.Key && first.Command == second.Command && first.Shift == second.Shift &&
		first.Alt == second.Alt && first.Twice == second.Twice
}

// shadows tells whether a command that comes first may take a key from one that comes after on
// purpose: a pane's, a dialog's or the editor's key comes before the window's same key, which
// still works everywhere else (Tab indents while editing, and moves between the panes otherwise).
func shadows(first, second command) bool {
	return first.place != anywhere && second.place == anywhere
}

// Every key runs one action where it is pressed: no action takes a key another one needs there,
// except an inner place's key before the window's.
func TestNoTwoCommandsShareAKeyInOnePlace(test *testing.T) {
	commands := newReader(Settings{Synchronous: true}).allCommands()
	for firstIndex, first := range commands {
		for secondIndex := firstIndex; secondIndex < len(commands); secondIndex++ {
			second := commands[secondIndex]
			if !overlaps(first.place, second.place) || shadows(first, second) {
				continue
			}
			if first.owner != "" && second.owner != "" && first.owner != second.owner {
				continue // two modes are never on at once
			}
			for keyIndex, firstKey := range first.Keys {
				for otherIndex, secondKey := range second.Keys {
					if firstIndex == secondIndex && otherIndex <= keyIndex {
						continue
					}
					if sameKeys(firstKey, secondKey) {
						test.Errorf("%s is the key of both %q and %q", shortcut.Label(firstKey), first.Description, second.Description)
					}
				}
			}
		}
	}
}

// Coddy's own keys are written as text, as a profile writes them: a text mistyped would name no
// keys and run nothing, so each must read as a key.
func TestEveryKeyDeclaredNamesAKey(test *testing.T) {
	application, _ := readerOfUses(test)
	for _, each := range application.allCommands() {
		for _, press := range each.Keys {
			if press.Key == input.KeyUnknown {
				test.Errorf("%q has a key that names none", each.Description)
			}
		}
	}
}

func TestTheHelpListsEveryCommand(test *testing.T) {
	application := newReader(Settings{Folders: []string{makeRepository(test)}, WorkingTree: true, Synchronous: true})
	// tall enough for the longest topic, which scrolls in a shorter window
	window, err := uitest.New(application.Build, uitest.Driver(application.Driver()), uitest.Size(1200, 2000))
	if err != nil {
		test.Fatal(err)
	}
	press(window, input.KeyF1)
	// the keys screen shows one topic at a time: each chip shows its own
	var texts []string
	for _, section := range application.KeySections() {
		if err := window.Click(section.Title); err != nil {
			test.Fatal(err)
		}
		window.Frames(2)
		texts = append(texts, window.Texts()...)
	}
	shown := strings.Join(strings.Fields(strings.Join(texts, " ")), " ")
	for _, command := range application.allCommands() {
		if command.owner != "" && command.owner != application.mode.Name() {
			continue // a key of another mode, listed while that mode is on
		}
		if !strings.Contains(shown, command.Description) {
			test.Errorf("the help does not say %q", command.Description)
		}
		for _, press := range command.Keys {
			// a key is drawn as a cap for each key pressed together
			if !strings.Contains(shown, controls.KeyCapWords(shortcut.Label(press))) {
				test.Errorf("the help does not show the key %q of %q", shortcut.Label(press), command.Description)
			}
		}
	}
}

// While editing, a key that types a character types it: no command of the file being edited
// takes one, and every command of the whole window keeps a key that types nothing.
func TestNoCommandTakesAKeyThatTypesWhileEditing(test *testing.T) {
	for _, command := range newReader(Settings{Synchronous: true}).allCommands() {
		working := 0
		for _, press := range command.Keys {
			if !press.Types() {
				working++
			} else if command.place == editing {
				test.Errorf("%q takes %s, which types, while editing", command.Description, shortcut.Label(press))
			}
		}
		if command.place == anywhere && working == 0 {
			test.Errorf("%q has no key that works while editing", command.Description)
		}
	}
}

// editingAFile opens a file whole with the keyboard in it, ready to edit.
func editingAFile(test *testing.T) (*Window, *uitest.Window) {
	folder := makeRepository(test)
	addLongRepository(test, folder)
	application := newReader(Settings{Folders: []string{folder}, WorkingTree: true, Synchronous: true, Open: "tides/coast.txt"})
	window := newWindow(test, application)
	application.focus = viewerPane
	application.viewer.SetMode(viewer.FileView)
	if !application.editing() {
		test.Fatal("the file open is not being edited")
	}
	return application, window
}

func TestAPlainLetterRunsNoCommandWhileEditing(test *testing.T) {
	application, window := editingAFile(test)
	press(window, input.KeyD)
	if application.viewer.Mode != viewer.FileView {
		test.Error("d while editing went to the diff")
	}
	press(window, input.KeyD, input.KeySuper)
	if application.viewer.Mode != viewer.DiffView {
		test.Error("⌘D while editing did not go to the diff")
	}
}

func TestEscStopsEditing(test *testing.T) {
	application, window := editingAFile(test)
	press(window, input.KeyEscape)
	if application.editing() || application.focus != sidebarPane {
		test.Error("Esc did not give the keyboard to the sidebar")
	}
}

func TestTheCodeScrolledAwayFromTheCaretStaysWhereItWasScrolled(test *testing.T) {
	application, window := editingAFile(test)
	window.Frames(2)
	// as the wheel does: the caret, on the first line, goes out of sight
	application.viewer.List.Offset = 20 * application.viewer.List.RowHeight
	window.Frames(2)
	if offset := application.viewer.List.Offset; offset == 0 {
		test.Error("the code scrolled down went back up to the caret, with no key pressed")
	}
	press(window, input.KeyDown)
	if first, _ := application.viewer.List.Visible(); first > 1 {
		test.Errorf("the caret moved and the code did not come back to it: the first line in sight is %d", first)
	}
}

// No shortcut is a letter, a number or a sign alone, or with Shift only: such a key is typed into a
// field or a file by mistake, and on other keyboards it is another letter.
func TestNoShortcutIsALetterNumberOrSignAlone(test *testing.T) {
	application, _ := readerOfUses(test)
	for _, each := range application.allCommands() {
		for _, press := range each.Keys {
			if !shortcut.Safe(press) {
				test.Errorf("%q runs %q alone", shortcut.Label(press), each.Description)
			}
		}
	}
}
