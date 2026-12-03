package shortcut

import (
	"errors"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/go-renderer/input"
)

// So a name always means one thing, the first command's.
func TestOfTwoCommandsSharingAnIDTheFirstKeepsItAndTheOtherIsTold(test *testing.T) {
	table, err := newTable([]Command{
		{Binding: Binding{Action: action.Action{ID: "save", Description: "first"}}},
		{Binding: Binding{Action: action.Action{ID: "save", Description: "second"}}},
	}, nil)
	if found, _ := table.Command("save"); !errors.Is(err, action.TakenID) || found.Description != "first" {
		test.Errorf("two commands named save gave %q and %v, want the first and action.id-taken", found.Description, err)
	}
}

func TestAProfilesKeysReplaceCoddysAndAreMarkedChanged(test *testing.T) {
	commands := []Command{
		{Binding: Binding{Action: action.Action{ID: "save"}, Keys: []Press{Chord("Command+S")}}},
		{Binding: Binding{Action: action.Action{ID: "quit"}, Keys: []Press{Chord("Command+Q")}}},
	}
	table, _ := newTable(commands, map[string][]string{"save": {"Alt+S"}, "quit": {"Command+Q"}})
	save, _ := table.Command("save")
	quit, _ := table.Command("quit")
	if Text(save.Keys[0]) != "Alt+S" || !save.Changed || quit.Changed {
		test.Errorf("save has %v (changed %t), quit changed %t", Text(save.Keys[0]), save.Changed, quit.Changed)
	}
}

func TestANewKeyIsTakenFromACommandOfTheSamePlaceOnly(test *testing.T) {
	const inSidebar Place = 1
	table, _ := newTable([]Command{
		{Binding: Binding{Action: action.Action{ID: "save", Description: "Save"}, Keys: []Press{Chord("Command+S")}}},
		{Binding: Binding{Action: action.Action{ID: "next", Description: "Next"}, Keys: []Press{Chord("Alt+N")}}, Place: inSidebar},
		{Binding: Binding{Action: action.Action{ID: "find", Description: "Find"}, Keys: []Press{Chord("Command+F")}}, Owner: "Review"},
	}, nil)
	if conflict := table.Conflict("next", Chord("Command+S")); conflict != "Save" {
		test.Errorf("⌘S in the sidebar conflicts with %q, want Save, which works anywhere", conflict)
	}
	keys := map[string][]string{}
	if err := table.SetKey(keys, "save", 0, Chord("Alt+N")); err != nil {
		test.Fatal(err)
	}
	if keys["save"][0] != "Alt+N" || keys["next"][0] != "" {
		test.Errorf("after giving ⌥N to save the profile writes %v", keys)
	}
	if err := table.SetKey(keys, "save", 3, Chord("Alt+M")); !errors.Is(err, NotAChord) {
		test.Errorf("a slot the command has not gave %v", err)
	}
}

func TestAChangedKeyTakesThePlaceOfCoddysAndKeepsWhetherItRepeats(test *testing.T) {
	builtIn := []Press{{Key: input.KeyF7, Repeats: true}, {Key: input.KeyF7, Shift: true}}
	applied := appliedKeys(builtIn, []string{"Alt+Down", ""})
	if len(applied) != 1 || Text(applied[0]) != "Alt+Down" || !applied[0].Repeats {
		test.Errorf("applied %+v, want only Alt+Down, repeating", applied)
	}
	if kept := appliedKeys(builtIn, nil); len(kept) != 2 || Label(kept[1]) != "⇧F7" {
		test.Errorf("with nothing written, applied %+v, want Coddy's two keys", kept)
	}
}
