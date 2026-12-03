package keymap

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut/keyprofile"
	"github.com/akrck02/go-renderer/input"
)

// recordingEditor is a keys section recording the first key of "find-text", in the person's
// profile Harbour, where opening a folder runs with Alt+O.
func recordingEditor(test *testing.T) *Editor {
	folder := test.TempDir()
	if err := keyprofile.Save(folder, keyprofile.Profile{Name: "Harbour", Keys: map[string][]string{"open-folder": {"Alt+O"}}}); err != nil {
		test.Fatal(err)
	}
	profiles, _ := keyprofile.LoadProfiles(folder, "Harbour")
	keymap, err := shortcut.NewKeymap(profiles, func() []shortcut.Command {
		return []shortcut.Command{
			{Binding: shortcut.Binding{Action: action.Action{ID: "open-folder", Description: "Open a folder"}, Keys: []shortcut.Press{shortcut.Chord("Command+O")}}},
			{Binding: shortcut.Binding{Action: action.Action{ID: "find-text", Description: "Find text"}, Keys: []shortcut.Press{shortcut.Chord("Command+F")}}},
		}
	})
	if err != nil {
		test.Fatal(err)
	}
	editor := NewEditor(&keymap, func() []Section { return nil })
	editor.recording = "find-text"
	return &editor
}

// pressing is the input of a frame where the keys were pressed, in order, and held.
func pressing(keys ...input.Key) frame.Keys {
	state := input.NewState()
	for _, key := range keys {
		state.Feed().SetKey(key, true)
	}
	return frame.KeysOf(state)
}

// findKey is the text of the first key that finds text now.
func findKey(editor *Editor) string {
	command, _ := editor.keymap.Command("find-text")
	return shortcut.Text(command.Keys[0])
}

func TestAChordRecordedBecomesTheActionsKey(test *testing.T) {
	editor := recordingEditor(test)
	editor.record(pressing(input.KeyAlt, input.KeyF))
	if editor.Recording() || findKey(editor) != "Alt+F" || editor.problem != "" {
		test.Errorf("after Alt+F: recording %v, find-text runs with %q, problem %q", editor.Recording(), findKey(editor), editor.problem)
	}
}

func TestAChordThatWouldTypeIsRefusedAndTheRecordingGoesOn(test *testing.T) {
	editor := recordingEditor(test)
	editor.record(pressing(input.KeyF))
	if !editor.Recording() || editor.problem == "" || findKey(editor) != "Command+F" {
		test.Errorf("after F alone: recording %v, problem %q, find-text runs with %q", editor.Recording(), editor.problem, findKey(editor))
	}
}

// A chord another action runs is not taken from it before the person says so.
func TestAChordOfAnotherActionWaitsForAnAnswer(test *testing.T) {
	editor := recordingEditor(test)
	editor.record(pressing(input.KeyAlt, input.KeyO))
	if editor.conflict != "Open a folder" || findKey(editor) != "Command+F" {
		test.Errorf("after Alt+O: conflict %q, find-text runs with %q; want it to wait, unchanged", editor.conflict, findKey(editor))
	}
}

func TestEscStopsRecordingAndChangesNothing(test *testing.T) {
	editor := recordingEditor(test)
	editor.record(pressing(input.KeyEscape))
	if editor.Recording() || findKey(editor) != "Command+F" {
		test.Errorf("after Esc: recording %v, find-text runs with %q", editor.Recording(), findKey(editor))
	}
}

func TestASearchKeepsTheActionsWhoseWordsOrKeysHoldIt(test *testing.T) {
	section := Section{Title: "Finding", Rows: []Row{
		{ID: "find-text", Description: "Find text", Keys: []string{"⌘F"}},
		{ID: "find-file", Description: "Find a file", Where: "In the sidebar", Keys: []string{"⌘P"}},
	}}
	ids := func(rows []Row) []string {
		var found []string
		for _, row := range rows {
			found = append(found, row.ID)
		}
		return found
	}
	cases := []struct {
		search string
		ids    []string
	}{
		{"", []string{"find-text", "find-file"}},
		{"finding", []string{"find-text", "find-file"}}, // the section's title keeps it whole
		{" TEXT ", []string{"find-text"}},
		{"sidebar", []string{"find-file"}},
		{"⌘p", []string{"find-file"}},
		{"lamp", nil},
	}
	for _, each := range cases {
		if found := ids(matching(section, each.search)); !slices.Equal(found, each.ids) {
			test.Errorf("searching %q finds %v, want %v", each.search, found, each.ids)
		}
	}
}
