package plugins

// Contributions are what a plugin adds to Coddy.
type Contributions struct {
	LanguageServer *LanguageServer `json:"languageServer"`
	Actions        []Action        `json:"actions"`
	// VersionControl, when set, reads the repositories that hold its marker.
	VersionControl *VersionControlContribution `json:"versionControl"`
	ReviewSource   *ReviewSourceContribution   `json:"reviewSource"`
	// Mode, when set, is a mode on the rail whose screen the plugin draws.
	Mode *ModeContribution `json:"mode"`
}
