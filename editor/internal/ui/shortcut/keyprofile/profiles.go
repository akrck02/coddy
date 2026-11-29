package keyprofile

import (
	"slices"
	"strings"
)

// Profiles are the person's profiles of keys, kept as files in a folder, and the one chosen. Each
// change is written to its file at once; Coddy's own profile has no file and cannot change.
type Profiles struct {
	folder string
	all    []Profile // sorted by name
	chosen string    // "" for Coddy's own
}

// LoadProfiles reads the profiles in a folder and chooses the one named, when it is there. A file
// that cannot be read is told in problems and left out.
func LoadProfiles(folder, chosen string) (Profiles, []error) {
	all, problems := Load(folder)
	profiles := Profiles{folder: folder, all: all}
	profiles.Choose(chosen)
	return profiles, problems
}

// Names are the names of the profiles to choose from: Coddy's own first, then the person's.
func (profiles *Profiles) Names() []string {
	names := []string{BuiltIn}
	for _, profile := range profiles.all {
		names = append(names, profile.Name)
	}
	return names
}

// Chosen is the name of the profile chosen, BuiltIn for Coddy's own.
func (profiles *Profiles) Chosen() string {
	if profiles.chosen == "" {
		return BuiltIn
	}
	return profiles.chosen
}

// Choose chooses a profile by its name; Coddy's name, or one not there, chooses Coddy's own.
func (profiles *Profiles) Choose(name string) {
	profiles.chosen = ""
	if profiles.index(name) >= 0 {
		profiles.chosen = name
	}
}

// Keys are the keys the profile chosen changes, by action ID; found is false for Coddy's own.
func (profiles *Profiles) Keys() (keys map[string][]string, found bool) {
	index := profiles.index(profiles.chosen)
	if index < 0 {
		return nil, false
	}
	return profiles.all[index].Keys, true
}

// New makes a profile, a copy of the one chosen, writes it and chooses it.
func (profiles *Profiles) New(name string) error {
	if profiles.index(name) >= 0 {
		return BadName
	}
	made := Profile{Name: name, Keys: map[string][]string{}}
	if keys, found := profiles.Keys(); found {
		for id, texts := range keys {
			made.Keys[id] = slices.Clone(texts)
		}
	}
	if err := Save(profiles.folder, made); err != nil {
		return err
	}
	profiles.all = append(profiles.all, made)
	slices.SortFunc(profiles.all, func(first, second Profile) int { return strings.Compare(first.Name, second.Name) })
	profiles.chosen = name
	return nil
}

// Rename gives the profile chosen another name; Coddy's own keeps its name, with BadName.
func (profiles *Profiles) Rename(name string) error {
	index := profiles.index(profiles.chosen)
	if index < 0 || profiles.index(name) >= 0 {
		return BadName
	}
	renamed := profiles.all[index]
	renamed.Name = name
	if err := Save(profiles.folder, renamed); err != nil {
		return err
	}
	if err := Remove(profiles.folder, profiles.chosen); err != nil {
		return err
	}
	profiles.all[index] = renamed
	profiles.chosen = name
	return nil
}

// Remove deletes the profile chosen and chooses Coddy's own; Coddy's own stays, with BadName.
func (profiles *Profiles) Remove() error {
	index := profiles.index(profiles.chosen)
	if index < 0 {
		return BadName
	}
	if err := Remove(profiles.folder, profiles.chosen); err != nil {
		return err
	}
	profiles.all = slices.Delete(profiles.all, index, index+1)
	profiles.chosen = ""
	return nil
}

// Change changes the keys of the profile chosen and writes it, unless change fails; Coddy's own
// cannot change, with BadName.
func (profiles *Profiles) Change(change func(keys map[string][]string) error) error {
	index := profiles.index(profiles.chosen)
	if index < 0 {
		return BadName
	}
	if err := change(profiles.all[index].Keys); err != nil {
		return err
	}
	return Save(profiles.folder, profiles.all[index])
}

// index is where a profile of a name is among the person's, -1 when it is not there.
func (profiles *Profiles) index(name string) int {
	return slices.IndexFunc(profiles.all, func(profile Profile) bool { return profile.Name == name })
}
