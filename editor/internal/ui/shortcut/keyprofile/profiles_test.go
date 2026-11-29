package keyprofile

import (
	"errors"
	"slices"
	"testing"
)

func TestANewProfileCopiesTheOneChosenIsWrittenAndIsChosen(test *testing.T) {
	folder := test.TempDir()
	if err := Save(folder, Profile{Name: "Harbour", Keys: map[string][]string{"open-folder": {"Alt+O"}}}); err != nil {
		test.Fatal(err)
	}
	profiles, problems := LoadProfiles(folder, "Harbour")
	if len(problems) != 0 || profiles.Chosen() != "Harbour" {
		test.Fatalf("loading chose %q, with the problems %v", profiles.Chosen(), problems)
	}
	if err := profiles.New("Lagoon"); err != nil {
		test.Fatal(err)
	}
	if names := profiles.Names(); !slices.Equal(names, []string{BuiltIn, "Harbour", "Lagoon"}) || profiles.Chosen() != "Lagoon" {
		test.Fatalf("the profiles are %v, %q chosen; want Lagoon added and chosen", names, profiles.Chosen())
	}
	if keys, _ := profiles.Keys(); !slices.Equal(keys["open-folder"], []string{"Alt+O"}) {
		test.Errorf("the copy opens a folder with %v, want Alt+O", keys["open-folder"])
	}
	if written, _ := Load(folder); len(written) != 2 {
		test.Errorf("%d profiles are written, want 2", len(written))
	}
	if err := profiles.New("Harbour"); !errors.Is(err, BadName) {
		test.Errorf("a second Harbour gave %v, want keyprofile.bad-name", err)
	}
}

func TestCoddysOwnProfileCannotBeChangedRenamedOrRemoved(test *testing.T) {
	profiles, _ := LoadProfiles(test.TempDir(), "")
	changed := false
	if err := profiles.Change(func(map[string][]string) error { changed = true; return nil }); !errors.Is(err, BadName) || changed {
		test.Errorf("changing Coddy's keys gave %v and changed them: %v", err, changed)
	}
	if err := profiles.Rename("Lagoon"); !errors.Is(err, BadName) {
		test.Errorf("renaming Coddy's profile gave %v", err)
	}
	if err := profiles.Remove(); !errors.Is(err, BadName) {
		test.Errorf("removing Coddy's profile gave %v", err)
	}
}

func TestAProfileRenamedOrRemovedLeavesNoFileBehind(test *testing.T) {
	folder := test.TempDir()
	profiles, _ := LoadProfiles(folder, "")
	if err := profiles.New("Harbour"); err != nil {
		test.Fatal(err)
	}
	if err := profiles.Rename("Lagoon"); err != nil {
		test.Fatal(err)
	}
	if written, _ := Load(folder); len(written) != 1 || written[0].Name != "Lagoon" || profiles.Chosen() != "Lagoon" {
		test.Fatalf("after renaming, %v are written and %q is chosen", written, profiles.Chosen())
	}
	if err := profiles.Remove(); err != nil {
		test.Fatal(err)
	}
	if written, _ := Load(folder); len(written) != 0 || profiles.Chosen() != BuiltIn {
		test.Errorf("after removing, %v are written and %q is chosen", written, profiles.Chosen())
	}
}

func TestAChangeThatFailsIsNotWritten(test *testing.T) {
	folder := test.TempDir()
	profiles, _ := LoadProfiles(folder, "")
	if err := profiles.New("Harbour"); err != nil {
		test.Fatal(err)
	}
	refused := errors.New("a chord of no keys")
	err := profiles.Change(func(keys map[string][]string) error { return refused })
	if written, _ := Load(folder); !errors.Is(err, refused) || len(written[0].Keys) != 0 {
		test.Errorf("a failed change gave %v and wrote %v", err, written[0].Keys)
	}
}
