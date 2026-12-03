package manifest

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestAManifestsSettingsAreReadAndTheBadOnesRefused(test *testing.T) {
	folder := test.TempDir()
	writeManifest(test, folder, "fine", `{"name": "fine", "command": ["fine"], "speaks": "coddy", "settings": [
		{"id": "url", "title": "Organisation URL", "description": "Where the projects are", "type": "text", "default": "https://example.com"},
		{"id": "token", "title": "Token", "type": "secret"},
		{"id": "drafts", "title": "Drafts", "type": "boolean", "default": true},
		{"id": "state", "title": "State", "type": "choice", "choices": ["open", "all"], "default": "all"}]}`)
	manifest, err := Read(filepath.Join(folder, "fine"))
	if err != nil || len(manifest.Settings) != 4 {
		test.Fatalf("the settings were read as %+v (%v)", manifest.Settings, err)
	}
	if url := manifest.Settings[0]; url.Title != "Organisation URL" || url.Description != "Where the projects are" || url.Default != "https://example.com" {
		test.Errorf("the first setting was read as %+v", url)
	}
	if state := manifest.Settings[3]; len(state.Choices) != 2 || state.Choices[1] != "all" {
		test.Errorf("the choice was read as %+v", state)
	}
	bad := map[string]string{
		"no-id":         `[{"title": "URL", "type": "text"}]`,
		"repeated-id":   `[{"id": "url", "type": "text"}, {"id": "url", "type": "secret"}]`,
		"unknown-type":  `[{"id": "url", "type": "colour"}]`,
		"empty-choices": `[{"id": "state", "type": "choice"}]`,
	}
	for name, settings := range bad {
		writeManifest(test, folder, name, `{"name": "`+name+`", "command": ["a"], "speaks": "coddy", "settings": `+settings+`}`)
		if _, err := Read(filepath.Join(folder, name)); !errors.Is(err, Invalid) {
			test.Errorf("%s was read with %v, want plugins.bad-manifest", name, err)
		}
	}
}
