package shortcut

import (
	"errors"
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut/keyprofile"
)

// harbourKeymap is a keymap of two commands, opening a folder and finding text, whose profile
// Harbour opens a folder with Alt+O; it starts on Harbour.
func harbourKeymap(test *testing.T) (*Keymap, string) {
	folder := test.TempDir()
	if err := keyprofile.Save(folder, keyprofile.Profile{Name: "Harbour", Keys: map[string][]string{"open-folder": {"Alt+O"}}}); err != nil {
		test.Fatal(err)
	}
	profiles, _ := keyprofile.LoadProfiles(folder, "Harbour")
	commands := func() []Command {
		return []Command{
			{Binding: Binding{Action: action.Action{ID: "open-folder", Description: "Open a folder"}, Keys: []Press{Chord("Command+O")}}},
			{Binding: Binding{Action: action.Action{ID: "find-text", Description: "Find text"}, Keys: []Press{Chord("Command+F")}}},
		}
	}
	keymap, err := NewKeymap(profiles, commands)
	if err != nil {
		test.Fatal(err)
	}
	return &keymap, folder
}

// keyOf is the text of a command's first key in the keymap, "" for none.
func keyOf(keymap *Keymap, id string) string {
	command, _ := keymap.Command(id)
	if len(command.Keys) == 0 {
		return ""
	}
	return Text(command.Keys[0])
}

func TestTheCommandsRunWithTheKeysOfTheProfileChosen(test *testing.T) {
	keymap, _ := harbourKeymap(test)
	if key := keyOf(keymap, "open-folder"); key != "Alt+O" {
		test.Errorf("in Harbour a folder opens with %q, want Alt+O", key)
	}
	keymap.Choose(keyprofile.BuiltIn)
	if key := keyOf(keymap, "open-folder"); key != "Command+O" {
		test.Errorf("with Coddy's own keys a folder opens with %q, want Command+O", key)
	}
}

func TestAKeyChangedRunsAtOnceAndIsWritten(test *testing.T) {
	keymap, folder := harbourKeymap(test)
	if err := keymap.ChangeKey("find-text", 0, Chord("Alt+F")); err != nil {
		test.Fatal(err)
	}
	if key := keyOf(keymap, "find-text"); key != "Alt+F" {
		test.Errorf("finding text runs with %q, want Alt+F", key)
	}
	written, _ := keyprofile.Load(folder)
	if len(written) != 1 || !slices.Equal(written[0].Keys["find-text"], []string{"Alt+F"}) {
		test.Errorf("the profile written is %v, want Alt+F to find text", written)
	}
}

func TestAKeyTakenFromAnotherCommandLeavesItWithout(test *testing.T) {
	keymap, _ := harbourKeymap(test)
	if conflict := keymap.Conflict("find-text", Chord("Alt+O")); conflict != "Open a folder" {
		test.Fatalf("Alt+O conflicts with %q, want Open a folder", conflict)
	}
	if err := keymap.ChangeKey("find-text", 0, Chord("Alt+O")); err != nil {
		test.Fatal(err)
	}
	if found, opened := keyOf(keymap, "find-text"), keyOf(keymap, "open-folder"); found != "Alt+O" || opened != "" {
		test.Errorf("finding text runs with %q and opening a folder with %q, want Alt+O and none", found, opened)
	}
}

func TestResettingACommandGivesItCoddysKeysAgain(test *testing.T) {
	keymap, _ := harbourKeymap(test)
	if err := keymap.ResetKeys("open-folder"); err != nil {
		test.Fatal(err)
	}
	if key := keyOf(keymap, "open-folder"); key != "Command+O" {
		test.Errorf("after the reset a folder opens with %q, want Command+O", key)
	}
}

func TestANewProfileIsChosenAndRemovingItGoesBackToCoddysKeys(test *testing.T) {
	keymap, _ := harbourKeymap(test)
	if err := keymap.New("Lagoon"); err != nil {
		test.Fatal(err)
	}
	if keymap.Chosen() != "Lagoon" || keyOf(keymap, "open-folder") != "Alt+O" {
		test.Fatalf("after New, %q is chosen and a folder opens with %q; want Lagoon, a copy of Harbour", keymap.Chosen(), keyOf(keymap, "open-folder"))
	}
	if err := keymap.Remove(); err != nil {
		test.Fatal(err)
	}
	if keymap.Chosen() != keyprofile.BuiltIn || keyOf(keymap, "open-folder") != "Command+O" {
		test.Errorf("after Remove, %q is chosen and a folder opens with %q; want Coddy's own keys", keymap.Chosen(), keyOf(keymap, "open-folder"))
	}
}

// A key that types a character would be lost to every file edited.
func TestAChordThatWouldTypeIsNotTakenAsAKey(test *testing.T) {
	keymap, _ := harbourKeymap(test)
	if err := keymap.ChangeKey("find-text", 0, Chord("Shift+F")); !errors.Is(err, NotAChord) || keyOf(keymap, "find-text") != "Command+F" {
		test.Errorf("Shift+F gave %v and finding text runs with %q; want shortcut.not-a-chord and Command+F", err, keyOf(keymap, "find-text"))
	}
}
