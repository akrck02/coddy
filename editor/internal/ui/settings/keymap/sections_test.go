package keymap

import (
	"slices"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
)

func TestCommandsAreListedByTopicSayingWhereEachWorks(test *testing.T) {
	const inLantern shortcut.Place = 1
	topics := []Topic{{Title: "Lamps", Icon: "lamp"}, {Title: "Typing", Icon: "pencil", Anywhere: true}}
	command := func(id string, topic int, place shortcut.Place, owner string, keys ...string) shortcut.Command {
		presses := make([]shortcut.Press, len(keys))
		for index, key := range keys {
			presses[index] = shortcut.Chord(key)
		}
		return shortcut.Command{Binding: shortcut.Binding{Action: action.Action{ID: id, Description: id}, Keys: presses},
			Topic: topic, Place: place, Owner: owner}
	}
	sections := Sections(topics, []shortcut.Command{
		command("light", 0, inLantern, "", "Command+L"),
		command("dim", 0, shortcut.Anywhere, "Harbour"),
		command("type", 1, inLantern, ""),
	}, map[shortcut.Place]string{inLantern: "In the lantern"})
	if len(sections) != 2 || sections[0].Title != "Lamps" || len(sections[0].Rows) != 2 || len(sections[1].Rows) != 1 {
		test.Fatalf("the sections are %+v", sections)
	}
	light, dim, typing := sections[0].Rows[0], sections[0].Rows[1], sections[1].Rows[0]
	if light.Where != "In the lantern" || !slices.Equal(light.Keys, []string{"⌘L"}) {
		test.Errorf("light works %q with %v, want in the lantern with ⌘L", light.Where, light.Keys)
	}
	if dim.Where != "In the Harbour mode" {
		test.Errorf("a mode's own command works %q", dim.Where)
	}
	if typing.Where != "" {
		test.Errorf("a command of a topic that works anywhere says %q", typing.Where)
	}
}
