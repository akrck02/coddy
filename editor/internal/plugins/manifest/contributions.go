package manifest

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

// TODO(akrck02): an action could say where it applies (a file, a selection, a project) and the
// keys that run it; every action applies to the file open, from the menu, until a plugin needs more.

// Action is something a plugin does with the file open, listed in Coddy's menu.
type Action struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// VersionControlContribution is a version control a plugin gives, and the file or folder that
// marks its repositories (".hg").
type VersionControlContribution struct {
	Name   string `json:"name"`
	Marker string `json:"marker"`
}

// ReviewSourceContribution is a review source a plugin gives ("GitHub"). Coddy asks it with
// sdk.ReviewListMethod and sdk.ReviewCommentsMethod.
type ReviewSourceContribution struct {
	Name string `json:"name"`
}

// ModeContribution is a mode a plugin adds, its icon one of Lucide's names ("list-todo").
// Coddy asks it for frames with screen.FrameMethod.
type ModeContribution struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}
