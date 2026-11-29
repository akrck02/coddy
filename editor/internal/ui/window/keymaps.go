package window

import (
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/action"

	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/go-renderer/failure"
)

// topic is the section of the keys screen a command is listed in.
type topic int

const (
	topicProjects topic = iota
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
var placeNames = map[place]string{inSidebar: "In the sidebar", inViewer: "In the file", editing: "While editing", inFinder: "In the finder", inSettings: "In the settings"}

// loadKeyProfiles reads the person's profiles of keys and chooses the one the settings name, if it
// is there. A profile that cannot be read is told, and left out.
func (application *Window) loadKeyProfiles() {
	profiles, problems := shortcut.Load(application.keymapsFolder())
	for _, problem := range problems {
		application.tellProblem(problem)
	}
	application.keyProfiles = profiles
	application.keyProfile = ""
	if application.profileIndex(application.settings.KeyProfile) >= 0 {
		application.keyProfile = application.settings.KeyProfile
	}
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
	var builtIn []command
	for _, group := range [][]command{application.modesOwnCommands(), application.paneCommands(),
		application.windowCommands(), application.modeCommands()} {
		builtIn = append(builtIn, group...)
	}
	table := slices.Clone(builtIn)
	if index := application.profileIndex(application.keyProfile); index >= 0 {
		profile := application.keyProfiles[index]
		for each := range table {
			if texts, changed := profile.Keys[table[each].ID]; changed {
				table[each].Keys = shortcut.Applied(table[each].Keys, texts)
			}
		}
	}
	application.builtInTable = builtIn
	application.commandTable = table
	byID, err := indexByID(table)
	if err != nil {
		application.toast = err.Error() // TestEveryCommandHasAnIdOfItsOwn keeps this from happening
	}
	application.byID = byID
	application.bindings = make([]shortcut.Binding, len(table))
	for index, each := range table {
		application.bindings[index] = application.applying(each).Binding
	}
}

// indexByID is where each command is in a table, by its ID; of two that share an ID the first
// keeps it, and the other is told with action.TakenID.
func indexByID(table []command) (map[string]int, error) {
	byID := make(map[string]int, len(table))
	var taken error
	for index, each := range table {
		if _, found := byID[each.ID]; found {
			taken = failure.Wrap(action.TakenID, each.ID, nil)
			continue
		}
		byID[each.ID] = index
	}
	return byID, taken
}

// Action is the action of an ID, making the window the action.Catalog its keys, buttons, menu and
// callers by name run actions through.
func (application *Window) Action(id string) (action.Action, bool) {
	index, found := application.byID[id]
	if !found {
		return action.Action{}, false
	}
	return application.commandTable[index].Action, true
}

// Binding is the action of an ID with the chosen profile's keys, applying wherever the keyboard
// is. An ID that names no action is a mistake the screen's tests find.
func (application *Window) Binding(id string) shortcut.Binding {
	index, known := application.byID[id]
	if !known {
		panic("window: no action is called " + id)
	}
	return application.commandTable[index].Binding
}

// profileIndex is where a profile of a name is among the person's, -1 when it is not there.
func (application *Window) profileIndex(name string) int {
	return slices.IndexFunc(application.keyProfiles, func(profile shortcut.Profile) bool { return profile.Name == name })
}

// KeySections are every command, by topic, with the keys of the profile chosen, for the keys
// screen; a double click, which selects a word, closes the caret's section.
func (application *Window) KeySections() []settings.KeySection {
	sections := make([]settings.KeySection, len(topicLooks))
	for index, look := range topicLooks {
		sections[index] = settings.KeySection{Title: look.title, Icon: look.icon}
	}
	for index, each := range application.commandTable {
		row := settings.KeyRow{ID: each.ID, Icon: each.Icon, Description: each.Description, Where: placeNames[each.place],
			Keys: labels(each.Keys), Changed: !sameChords(each.Keys, application.builtInTable[index].Keys)}
		if each.owner != "" {
			row.Where = "In the " + each.owner + " mode"
		}
		if each.topic == topicEditing || each.topic == topicCaret {
			row.Where = ""
		}
		sections[each.topic].Rows = append(sections[each.topic].Rows, row)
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

// sameChords tells whether two lists of keys are the same keys, in the same order.
func sameChords(first, second []shortcut.Press) bool {
	return slices.EqualFunc(first, second, func(one, other shortcut.Press) bool { return shortcut.Text(one) == shortcut.Text(other) })
}

// KeyProfiles are the names of the profiles to choose from: Coddy's own first, then the person's.
func (application *Window) KeyProfiles() []string {
	names := []string{shortcut.BuiltIn}
	for _, profile := range application.keyProfiles {
		names = append(names, profile.Name)
	}
	return names
}

// KeyProfile is the name of the profile chosen, to start with it the next time.
func (application *Window) KeyProfile() string {
	if application.keyProfile == "" {
		return shortcut.BuiltIn
	}
	return application.keyProfile
}

// ChooseKeyProfile runs the commands with a profile's keys, from this frame on; Coddy's name, or
// one not there, chooses Coddy's own keys.
func (application *Window) ChooseKeyProfile(name string) {
	application.keyProfile = ""
	if application.profileIndex(name) >= 0 {
		application.keyProfile = name
	}
	application.buildCommandTable()
}

// NewKeyProfile makes a profile of the person's, a copy of the one chosen, saves it and chooses it.
func (application *Window) NewKeyProfile(name string) error {
	if application.profileIndex(name) >= 0 {
		return shortcut.BadName
	}
	made := shortcut.Profile{Name: name, Keys: map[string][]string{}}
	if index := application.profileIndex(application.keyProfile); index >= 0 {
		for id, texts := range application.keyProfiles[index].Keys {
			made.Keys[id] = slices.Clone(texts)
		}
	}
	if err := shortcut.Save(application.keymapsFolder(), made); err != nil {
		return err
	}
	application.keyProfiles = append(application.keyProfiles, made)
	slices.SortFunc(application.keyProfiles, func(first, second shortcut.Profile) int { return strings.Compare(first.Name, second.Name) })
	application.ChooseKeyProfile(name)
	return nil
}

// RenameKeyProfile gives the profile chosen another name; Coddy's own keeps its name.
func (application *Window) RenameKeyProfile(name string) error {
	index := application.profileIndex(application.keyProfile)
	if index < 0 || application.profileIndex(name) >= 0 {
		return shortcut.BadName
	}
	renamed := application.keyProfiles[index]
	renamed.Name = name
	if err := shortcut.Save(application.keymapsFolder(), renamed); err != nil {
		return err
	}
	if err := shortcut.Remove(application.keymapsFolder(), application.keyProfile); err != nil {
		return err
	}
	application.keyProfiles[index] = renamed
	application.keyProfile = name
	return nil
}

// RemoveKeyProfile deletes the profile chosen and goes back to Coddy's own keys.
func (application *Window) RemoveKeyProfile() error {
	index := application.profileIndex(application.keyProfile)
	if index < 0 {
		return shortcut.BadName
	}
	if err := shortcut.Remove(application.keymapsFolder(), application.keyProfile); err != nil {
		return err
	}
	application.keyProfiles = slices.Delete(application.keyProfiles, index, index+1)
	application.ChooseKeyProfile("")
	return nil
}

// KeyConflict is what the keys run already, in a place the command of an id works in too: its
// description, "" when they run nothing there.
func (application *Window) KeyConflict(id string, press shortcut.Press) string {
	changed, found := application.commandOf(id)
	if !found {
		return ""
	}
	for _, each := range application.commandTable {
		if each.ID == id || !shareKeyboard(changed, each) {
			continue
		}
		for _, other := range each.Keys {
			if shortcut.Text(other) == shortcut.Text(press) {
				return each.Description
			}
		}
	}
	return ""
}

// shareKeyboard tells whether two commands can answer the same keys at once: one works anywhere,
// or both in the same place, and neither is kept to a mode the other is not.
func shareKeyboard(first, second command) bool {
	samePlace := first.place == second.place || first.place == anywhere || second.place == anywhere
	return samePlace && (first.owner == "" || second.owner == "" || first.owner == second.owner)
}

// SetKey makes a chord a command's key at slot, in the chosen profile, and saves it; another
// command loses the chord where both work. A chord that could be typed by mistake is refused.
func (application *Window) SetKey(id string, slot int, press shortcut.Press) error {
	index := application.profileIndex(application.keyProfile)
	if index < 0 {
		return shortcut.BadName
	}
	if !shortcut.Safe(press) {
		return shortcut.NotAChord
	}
	changed, found := application.commandOf(id)
	if !found || slot < 0 || slot >= len(changed.Keys) {
		return shortcut.NotAChord
	}
	profile := application.keyProfiles[index]
	for _, each := range application.commandTable {
		if each.ID == id || !shareKeyboard(changed, each) {
			continue
		}
		for other, chord := range each.Keys {
			if shortcut.Text(chord) == shortcut.Text(press) {
				profile.Keys[each.ID] = writtenKeys(profile.Keys[each.ID], each.Keys)
				profile.Keys[each.ID][other] = ""
			}
		}
	}
	profile.Keys[id] = writtenKeys(profile.Keys[id], changed.Keys)
	profile.Keys[id][slot] = shortcut.Text(press)
	return application.saveKeyProfile(profile)
}

// ResetKeys gives a command Coddy's own keys again, in the profile chosen.
func (application *Window) ResetKeys(id string) error {
	index := application.profileIndex(application.keyProfile)
	if index < 0 {
		return shortcut.BadName
	}
	profile := application.keyProfiles[index]
	delete(profile.Keys, id)
	return application.saveKeyProfile(profile)
}

// saveKeyProfile writes a profile changed, and runs the commands with its keys from now on.
func (application *Window) saveKeyProfile(profile shortcut.Profile) error {
	if err := shortcut.Save(application.keymapsFolder(), profile); err != nil {
		return err
	}
	application.buildCommandTable()
	return nil
}

// writtenKeys are a command's keys as a profile writes them: the profile's own, else the current.
func writtenKeys(written []string, keys []shortcut.Press) []string {
	if len(written) > 0 {
		return written
	}
	texts := make([]string, len(keys))
	for index, press := range keys {
		texts[index] = shortcut.Text(press)
	}
	return texts
}

// commandOf is the command of an id, with the keys it has now.
func (application *Window) commandOf(id string) (command, bool) {
	for _, each := range application.commandTable {
		if each.ID == id {
			return each, true
		}
	}
	return command{}, false
}
