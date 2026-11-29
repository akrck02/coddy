package shortcut

import "github.com/akrck02/coddy/editor/internal/ui/shortcut/keyprofile"

// Keymap is a window's commands with the keys of the profile chosen, made again whenever the
// profile, one of its keys or the commands themselves change: the window runs them, and the keys
// section of the settings changes them. Its Table is always the one the keys now run.
type Keymap struct {
	Table
	profiles keyprofile.Profiles
	// commands makes the window's commands, with Coddy's own keys, in the order keys are matched
	commands func() []Command
}

// NewKeymap is the keymap of the commands made by commands, with the keys of the profile chosen
// in profiles. Two commands sharing an id are told with action.TakenID; the first keeps it.
func NewKeymap(profiles keyprofile.Profiles, commands func() []Command) (Keymap, error) {
	keymap := Keymap{profiles: profiles, commands: commands}
	err := keymap.Build()
	return keymap, err
}

// Build makes the table again, for commands that changed (another mode, a plugin's): the commands
// made anew, with the chosen profile's keys.
func (keymap *Keymap) Build() error {
	profile, _ := keymap.profiles.Keys()
	table, err := NewTable(keymap.commands(), profile)
	keymap.Table = table
	return err
}

// Names are the names of the profiles to choose from: Coddy's own first, then the person's.
func (keymap *Keymap) Names() []string { return keymap.profiles.Names() }

// Chosen is the name of the profile chosen, keyprofile.BuiltIn for Coddy's own.
func (keymap *Keymap) Chosen() string { return keymap.profiles.Chosen() }

// Choose runs the commands with a profile's keys; keyprofile.BuiltIn, or a name not there, with Coddy's own.
func (keymap *Keymap) Choose(name string) {
	keymap.profiles.Choose(name)
	_ = keymap.Build() // the commands are those built already: their ids were told then
}

// New makes a profile of the person's, a copy of the one chosen, writes it and chooses it.
func (keymap *Keymap) New(name string) error { return keymap.built(keymap.profiles.New(name)) }

// Rename gives the profile chosen another name; Coddy's own keeps its name. The keys stay.
func (keymap *Keymap) Rename(name string) error { return keymap.profiles.Rename(name) }

// Remove deletes the profile chosen and goes back to Coddy's own keys.
func (keymap *Keymap) Remove() error { return keymap.built(keymap.profiles.Remove()) }

// ChangeKey makes a chord a command's key at slot, in the profile chosen, and writes it; another
// command loses the chord where both work. A chord that could be typed by mistake is refused.
func (keymap *Keymap) ChangeKey(id string, slot int, press Press) error {
	return keymap.built(keymap.profiles.Change(func(keys map[string][]string) error {
		return keymap.Table.SetKey(keys, id, slot, press)
	}))
}

// ResetKeys gives a command Coddy's own keys again, in the profile chosen.
func (keymap *Keymap) ResetKeys(id string) error {
	return keymap.built(keymap.profiles.Change(func(keys map[string][]string) error {
		delete(keys, id)
		return nil
	}))
}

// built makes the table again after a change of the profiles, unless the change failed with err,
// which it gives back.
func (keymap *Keymap) built(err error) error {
	if err != nil {
		return err
	}
	_ = keymap.Build() // as in Choose: only the keys changed, and they were checked as written
	return nil
}
