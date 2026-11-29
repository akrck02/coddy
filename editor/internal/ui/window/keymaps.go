package window

import (
	"github.com/akrck02/coddy/editor/internal/action"

	"github.com/akrck02/coddy/editor/internal/ui/settings/keymap"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
)

// The topics are the sections of the keys screen a command is listed in, in the order they show.
const (
	topicProjects = iota
	topicFinding
	topicChanges
	topicCode
	topicEditing
	topicCaret
	topicView
	topicWindow
	topicModes
)

// topicLooks are each topic's title and icon on the keys screen, in the order the sections show.
var topicLooks = [...]struct{ title, icon string }{
	topicProjects: {"Projects and files", "folder-tree"},
	topicFinding:  {"Finding", "search"},
	topicChanges:  {"Changes and review", "git-compare"},
	topicCode:     {"Code", "code"},
	topicEditing:  {"Editing", "pencil"},
	topicCaret:    {"Moving the caret", "text-cursor-input"},
	topicView:     {"View", "eye"},
	topicWindow:   {"Window", "app-window"},
	topicModes:    {"Modes", "layers"},
}

// placeNames say where a command works, when not anywhere, beside it on the keys screen.
var placeNames = map[shortcut.Place]string{inSidebar: "In the sidebar", inViewer: "In the file", editing: "While editing", inFinder: "In the finder", inSettings: "In the settings"}

// loadKeyProfiles reads the person's profiles of keys, chooses the one the settings name, if it
// is there, and makes the commands with its keys. A profile that cannot be read is told, and left out.
func (application *Window) loadKeyProfiles() {
	profiles, problems := shortcut.LoadProfiles(application.keymapsFolder(), application.settings.KeyProfile)
	for _, problem := range problems {
		application.tellProblem(problem)
	}
	keymap, err := shortcut.NewKeymap(profiles, application.listCommands)
	if err != nil {
		application.toast.Say(err.Error()) // TestEveryCommandHasAnIdOfItsOwn keeps this from happening
	}
	application.commands = keymap
}

// keymapsFolder is where the profiles of keys are kept.
func (application *Window) keymapsFolder() string {
	if application.settings.KeymapsFolder != "" {
		return application.settings.KeymapsFolder
	}
	return shortcut.Folder()
}

// listCommands are the window's commands with Coddy's keys: the mode's own first, then the
// panes', then the window's.
func (application *Window) listCommands() []shortcut.Command {
	var commands []shortcut.Command
	for _, group := range [][]shortcut.Command{application.modesOwnCommands(), application.paneCommands(),
		application.windowCommands(), application.modeCommands()} {
		commands = append(commands, group...)
	}
	return commands
}

// Action is the action of an ID, making the window the action.Catalog its keys, buttons, menu and
// callers by name run actions through.
func (application *Window) Action(id string) (action.Action, bool) {
	return application.commands.Action(id)
}

// Binding is the action of an ID with the chosen profile's keys, applying wherever the keyboard
// is. An ID that names no action is a mistake the screen's tests find.
func (application *Window) Binding(id string) shortcut.Binding {
	command, known := application.commands.Command(id)
	if !known {
		panic("window: no action is called " + id)
	}
	return command.Binding
}

// keySections are every command, by topic, with the keys of the profile chosen, for the keys
// screen; a double click, which selects a word, closes the caret's section.
func (application *Window) keySections() []keymap.Section {
	sections := make([]keymap.Section, len(topicLooks))
	for index, look := range topicLooks {
		sections[index] = keymap.Section{Title: look.title, Icon: look.icon}
	}
	for _, each := range application.commands.Commands() {
		row := keymap.Row{ID: each.ID, Icon: each.Icon, Description: each.Description, Where: placeNames[each.Place],
			Keys: labels(each.Keys), Changed: each.Changed}
		if each.Owner != "" {
			row.Where = "In the " + each.Owner + " mode"
		}
		if each.Topic == topicEditing || each.Topic == topicCaret {
			row.Where = ""
		}
		sections[each.Topic].Rows = append(sections[each.Topic].Rows, row)
	}
	// the mouse is no action, but listed so the section is whole; it cannot change
	sections[topicCaret].Rows = append(sections[topicCaret].Rows, keymap.Row{Icon: "text-select", Description: "Select a word", Keys: []string{"Double click"}})
	return sections
}

// labels are how the keys screen writes each of a command's keys.
func labels(presses []shortcut.Press) []string {
	written := make([]string, len(presses))
	for index, press := range presses {
		written[index] = shortcut.Label(press)
	}
	return written
}

// KeyProfile is the name of the profile chosen, to start with it the next time.
func (application *Window) KeyProfile() string { return application.commands.Chosen() }
