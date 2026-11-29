package plugins

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/plugins/keyring"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
	"github.com/akrck02/coddy/sdk"
)

// settingsPlugin is a plugin with one setting of each type, read by Find.
func settingsPlugin(test *testing.T, plugins string) *Plugin {
	test.Helper()
	installPlugin(test, plugins, "lamp", `{"name": "lamp", "command": ["lamp"], "speaks": "coddy", "settings": [
		{"id": "host", "type": "text", "default": "lamps.example.com"},
		{"id": "token", "type": "secret"},
		{"id": "dim", "type": "boolean"},
		{"id": "colour", "type": "choice", "choices": ["warm", "cold"]}]}`)
	found := Find(plugins, nil)
	if len(found) != 1 || found[0].Failed() {
		test.Fatalf("found %+v", found)
	}
	return found[0]
}

// fakeKeyring keeps secrets in memory; with unavailable set it is a computer without a keyring.
type fakeKeyring struct {
	secrets     map[string]string
	unavailable bool
}

func (fake *fakeKeyring) Read(service, account string) (string, error) {
	secret, found := fake.secrets[service+" "+account]
	switch {
	case fake.unavailable:
		return "", keyring.NotAvailable
	case !found:
		return "", keyring.NotFound
	}
	return secret, nil
}

func (fake *fakeKeyring) Write(service, account, secret string) error {
	if fake.unavailable {
		return keyring.NotAvailable
	}
	if fake.secrets == nil {
		fake.secrets = map[string]string{}
	}
	fake.secrets[service+" "+account] = secret
	return nil
}

func (fake *fakeKeyring) Delete(service, account string) error {
	if fake.unavailable {
		return keyring.NotAvailable
	}
	delete(fake.secrets, service+" "+account)
	return nil
}

// The file says which servers the person uses, so only its owner can read it.
func TestASettingsValuesAreKeptAndReadBackWithTheirDefaults(test *testing.T) {
	plugins := filepath.Join(test.TempDir(), "plugins")
	plugin := settingsPlugin(test, plugins)
	plugin.secrets = &fakeKeyring{}
	want := map[string]any{"host": "lamps.example.com", "token": "", "dim": false, "colour": "warm"}
	for id, value := range want {
		if plugin.Values[id] != value {
			test.Errorf("before any is set, %s is %v, want %v", id, plugin.Values[id], value)
		}
	}
	if err := plugin.Choose("dim", true); err != nil {
		test.Fatal(err)
	}
	if err := plugin.Choose("colour", "cold"); err != nil {
		test.Fatal(err)
	}
	read := settingsPlugin(test, plugins)
	if read.Values["dim"] != true || read.Values["colour"] != "cold" || read.Values["host"] != "lamps.example.com" {
		test.Errorf("read back, the values are %v", read.Values)
	}
	file := filepath.Join(filepath.Dir(plugins), settingsFolderName, "lamp.json")
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != settingsFileMode {
		test.Errorf("the settings file is %v (%v), want mode %o", info, err, settingsFileMode)
	}
}

// A file can be copied, backed up or read by other programs; a keyring cannot.
func TestASecretIsKeptInTheKeyringAndNeverInTheSettingsFile(test *testing.T) {
	plugins := filepath.Join(test.TempDir(), "plugins")
	plugin := settingsPlugin(test, plugins)
	keeping := &fakeKeyring{}
	plugin.secrets = keeping
	if err := plugin.Choose("dim", true); err != nil {
		test.Fatal(err)
	}
	if err := plugin.Choose("token", "lamp oil"); err != nil {
		test.Fatal(err)
	}
	if keeping.secrets["coddy lamp/token"] != "lamp oil" {
		test.Errorf("the keyring keeps %v", keeping.secrets)
	}
	if plugin.Values["token"] != "lamp oil" || plugin.Values["dim"] != true {
		test.Errorf("the values shown are %v", plugin.Values)
	}
	content, err := os.ReadFile(filepath.Join(filepath.Dir(plugins), settingsFolderName, "lamp.json"))
	if err != nil || strings.Contains(string(content), "lamp oil") || strings.Contains(string(content), "token") {
		test.Errorf("the settings file holds %s (%v)", content, err)
	}
	if read := settingsPlugin(test, plugins); read.Values["token"] != "" {
		test.Errorf("read back, the secret is %v, want it read only from the keyring", read.Values["token"])
	}
	if err := plugin.Choose("token", ""); err != nil || len(keeping.secrets) != 0 {
		test.Errorf("an emptied secret left %v in the keyring (%v)", keeping.secrets, err)
	}
}

// There is no file to fall back to: anyone who has it could read the secret.
func TestASecretOnAComputerWithoutAKeyringIsNotSaved(test *testing.T) {
	plugins := filepath.Join(test.TempDir(), "plugins")
	plugin := settingsPlugin(test, plugins)
	plugin.secrets = &fakeKeyring{unavailable: true}
	if err := plugin.Choose("token", "lamp oil"); !errors.Is(err, keyring.NotAvailable) {
		test.Errorf("saving a secret without a keyring gave %v, want keyring.not-available", err)
	}
	if plugin.Values["token"] != "" {
		test.Errorf("the secret not saved is shown as %v", plugin.Values["token"])
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(plugins), settingsFolderName, "lamp.json")); !errors.Is(err, fs.ErrNotExist) {
		test.Errorf("a settings file was written: %v", err)
	}
}

func TestASecretReachesThePluginFromTheKeyringAsItStarts(test *testing.T) {
	plugin := fake(test)
	plugin.Settings = []manifest.Setting{{ID: "greeting", Type: manifest.SettingSecret}}
	plugin.secrets = &fakeKeyring{secrets: map[string]string{"coddy fake/greeting": "psst"}}
	if err := plugin.readSettings(test.TempDir()); err != nil {
		test.Fatal(err)
	}
	greeted, err := Ask(context.Background(), plugin, sdk.RunActionMethod, sdk.ActionParams{Action: "greeting"})
	if err != nil || greeted.Note != "psst" {
		test.Errorf("the plugin was given %+v (%v), want the keyring's secret", greeted, err)
	}
}

func TestAChangedValueReachesThePluginAtItsNextStart(test *testing.T) {
	plugin := fake(test)
	plugin.Settings = []manifest.Setting{{ID: "greeting", Type: manifest.SettingText, Default: "hello"}}
	if err := plugin.readSettings(test.TempDir()); err != nil {
		test.Fatal(err)
	}
	greeted, err := Ask(context.Background(), plugin, sdk.RunActionMethod, sdk.ActionParams{Action: "greeting"})
	if err != nil || greeted.Note != "hello" {
		test.Fatalf("before a change, the plugin greeted %+v (%v)", greeted, err)
	}
	if err := plugin.Choose("greeting", "good evening"); err != nil {
		test.Fatal(err)
	}
	greeted, err = Ask(context.Background(), plugin, sdk.RunActionMethod, sdk.ActionParams{Action: "greeting"})
	if err != nil || greeted.Note != "good evening" {
		test.Errorf("after a change, the plugin greeted %+v (%v)", greeted, err)
	}
}
