package plugins

import (
	"maps"

	"github.com/akrck02/coddy/editor/internal/plugins/keyring"
	"github.com/akrck02/go-renderer/failure"
)

// secretsService is the keyring's service for plugins' secrets, each the account "<plugin>/<id>".
const secretsService = "coddy"

// Keyring keeps the values of plugins' secret settings, never written to their files.
type Keyring interface {
	Read(service, account string) (string, error)
	Write(service, account, secret string) error
	Delete(service, account string) error
}

func (plugin *Plugin) keyring() Keyring {
	if plugin.secrets == nil {
		return keyring.System
	}
	return plugin.secrets
}

func (plugin *Plugin) secretAccount(id string) string { return plugin.Name + "/" + id }

// chooseSecret keeps a secret in the keyring, or forgets it when empty; without a keyring it fails
// with keyring.NotAvailable.
func (plugin *Plugin) chooseSecret(id string, value any) error {
	secret, _ := value.(string) // a secret is text; anything else is none
	account := plugin.secretAccount(id)
	var err error
	if secret == "" {
		err = plugin.keyring().Delete(secretsService, account)
	} else {
		err = plugin.keyring().Write(secretsService, account, secret)
	}
	if err != nil {
		return failure.Wrap(SettingsNotSaved, plugin.Name+": its secret "+id, err)
	}
	values := maps.Clone(plugin.Values)
	values[id] = secret
	plugin.lock.Lock()
	defer plugin.lock.Unlock()
	plugin.Values = values
	plugin.stopLocked()
	return nil
}
