package keymap

import "github.com/akrck02/coddy/editor/internal/ui/shortcut"

// Topic is a section of the keys screen: its title and icon, and whether its commands work
// wherever the keyboard is, so their rows need not say where.
type Topic struct {
	Title, Icon string
	Anywhere    bool
}

// Sections are the commands listed by their topic, in the topics' order, each row with its keys
// written and where it works: its place's name, or the mode it is kept to.
func Sections(topics []Topic, commands []shortcut.Command, places map[shortcut.Place]string) []Section {
	sections := make([]Section, len(topics))
	for index, topic := range topics {
		sections[index] = Section{Title: topic.Title, Icon: topic.Icon}
	}
	for _, each := range commands {
		row := Row{ID: each.ID, Icon: each.Icon, Description: each.Description, Where: places[each.Place],
			Keys: Labels(each.Keys), Changed: each.Changed}
		if each.Owner != "" {
			row.Where = "In the " + each.Owner + " mode"
		}
		if topics[each.Topic].Anywhere {
			row.Where = ""
		}
		sections[each.Topic].Rows = append(sections[each.Topic].Rows, row)
	}
	return sections
}

// Labels are how the keys screen writes each of a command's keys.
func Labels(presses []shortcut.Press) []string {
	written := make([]string, len(presses))
	for index, press := range presses {
		written[index] = shortcut.Label(press)
	}
	return written
}
