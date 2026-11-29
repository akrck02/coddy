package manifest

import "slices"

// The types of a plugin's setting, as its manifest gives them.
const (
	SettingText = "text"
	// SettingSecret is text shown masked and kept in the keyring: a token, a password.
	SettingSecret  = "secret"
	SettingBoolean = "boolean"
	SettingChoice  = "choice"
)

// Setting is something a person can set for a plugin, as its manifest declares it.
type Setting struct {
	// ID names the setting in the values the plugin's program is given: "organisationURL".
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// Type is SettingText, SettingSecret, SettingBoolean or SettingChoice.
	Type string `json:"type"`
	// Default is a string, or a bool for SettingBoolean; without one, empty, off or the first choice.
	Default any `json:"default"`
	// Choices are what a SettingChoice may be, in the order they are offered.
	Choices []string `json:"choices"`
}

// settingsProblem tells what is wrong in a manifest's settings, empty when nothing is.
func settingsProblem(settings []Setting) (problem string) {
	seen := map[string]bool{}
	for _, setting := range settings {
		switch {
		case setting.ID == "":
			return "a setting needs an id"
		case seen[setting.ID]:
			return "two settings have the id " + setting.ID
		case !slices.Contains([]string{SettingText, SettingSecret, SettingBoolean, SettingChoice}, setting.Type):
			return "the setting " + setting.ID + ` has a type that is not "text", "secret", "boolean" or "choice"`
		case setting.Type == SettingChoice && len(setting.Choices) == 0:
			return "the setting " + setting.ID + " is a choice without choices"
		}
		seen[setting.ID] = true
	}
	return ""
}

// ValueOf is the value read when it fits the setting's type, else its default, else its zero.
func (setting Setting) ValueOf(read any) any {
	for _, candidate := range []any{read, setting.Default} {
		switch value := candidate.(type) {
		case bool:
			if setting.Type == SettingBoolean {
				return value
			}
		case string:
			if setting.Type == SettingChoice && slices.Contains(setting.Choices, value) {
				return value
			}
			if setting.Type == SettingText || setting.Type == SettingSecret {
				return value
			}
		}
	}
	switch setting.Type {
	case SettingBoolean:
		return false
	case SettingChoice:
		return setting.Choices[0]
	}
	return ""
}
