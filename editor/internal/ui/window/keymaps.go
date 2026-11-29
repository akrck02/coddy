package window

import (
	"github.com/akrck02/coddy/editor/internal/action"

	"github.com/akrck02/coddy/editor/internal/ui/settings"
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

// loadKeyProfiles reads the person's profiles of keys and chooses the one the settings name, if it
// is there. A profile that cannot be read is told, and left out.
func (application *Window) loadKeyProfiles() {
	profiles, problems := shortcut.LoadProfiles(application.keymapsFolder(), application.settings.KeyProfile)
	for _, problem := range problems {
		application.tellProblem(problem)
	}
	application.keyProfiles = profiles
}

// keymapsFolder is where the profiles of keys are kept.
func (application *Window) keymapsFolder() string {
	if application.settings.KeymapsFolder != "" {
		return application.settings.KeymapsFolder
	}
	return shortcut.Folder()
}

// buildCommandTable makes the commands with Coddy's keys and the chosen profile's, when the
// profile or a key changes: the mode's own first, then the panes', then the window's.
func (application *Window) buildCommandTable() {
	var commands []shortcut.Command
	for _, group := range [][]shortcut.Command{application.modesOwnCommands(), application.paneCommands(),
		application.windowCommands(), application.modeCommands()} {
		commands = append(commands, group...)
	}
	profile, _ := application.keyProfiles.Keys()
	table, err := shortcut.NewTable(commands, profile)
	if err != nil {
		application.toast.Say(err.Error()) // TestEveryCommandHasAnIdOfItsOwn keeps this from happening
	}
	application.commands = table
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

// KeySections are every command, by topic, with the keys of the profile chosen, for the keys
// screen; a double click, which selects a word, closes the caret's section.
func (application *Window) KeySections() []settings.KeySection {
	sections := make([]settings.KeySection, len(topicLooks))
	for index, look := range topicLooks {
		sections[index] = settings.KeySection{Title: look.title, Icon: look.icon}
	}
	for _, each := range application.commands.Commands() {
		row := settings.KeyRow{ID: each.ID, Icon: each.Icon, Description: each.Description, Where: placeNames[each.Place],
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
	sections[topicCaret].Rows = append(sections[topicCaret].Rows, settings.KeyRow{Icon: "text-select", Description: "Select a word", Keys: []string{"Double click"}})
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

// KeyProfiles are the names of the profiles to choose from: Coddy's own first, then the person's.
func (application *Window) KeyProfiles() []string { return application.keyProfiles.Names() }

// KeyProfile is the name of the profile chosen, to start with it the next time.
func (application *Window) KeyProfile() string { return application.keyProfiles.Chosen() }

// ChooseKeyProfile runs the commands with a profile's keys, from this frame on; Coddy's name, or
// one not there, chooses Coddy's own keys.
func (application *Window) ChooseKeyProfile(name string) {
	application.keyProfiles.Choose(name)
	application.buildCommandTable()
}

// NewKeyProfile makes a profile of the person's, a copy of the one chosen, saves it and chooses it.
func (application *Window) NewKeyProfile(name string) error {
	return application.changedKeys(application.keyProfiles.New(name))
}

// RenameKeyProfile gives the profile chosen another name; Coddy's own keeps its name.
func (application *Window) RenameKeyProfile(name string) error {
	return application.keyProfiles.Rename(name)
}

// RemoveKeyProfile deletes the profile chosen and goes back to Coddy's own keys.
func (application *Window) RemoveKeyProfile() error {
	return application.changedKeys(application.keyProfiles.Remove())
}

// KeyConflict is what the keys run already, in a place the command of an id works in too: its
// description, "" when they run nothing there.
func (application *Window) KeyConflict(id string, press shortcut.Press) string {
	return application.commands.Conflict(id, press)
}

// SetKey makes a chord a command's key at slot, in the chosen profile, and saves it; another
// command loses the chord where both work. A chord that could be typed by mistake is refused.
func (application *Window) SetKey(id string, slot int, press shortcut.Press) error {
	return application.changedKeys(application.keyProfiles.Change(func(keys map[string][]string) error {
		return application.commands.SetKey(keys, id, slot, press)
	}))
}

// ResetKeys gives a command Coddy's own keys again, in the profile chosen.
func (application *Window) ResetKeys(id string) error {
	return application.changedKeys(application.keyProfiles.Change(func(keys map[string][]string) error {
		delete(keys, id)
		return nil
	}))
}

// changedKeys runs the commands with the keys of the profile chosen from now on, unless changing
// it failed with err, which it gives back.
func (application *Window) changedKeys(err error) error {
	if err != nil {
		return err
	}
	application.buildCommandTable()
	return nil
}
