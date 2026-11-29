package plugins

// ModeContribution is a mode a plugin adds, its icon one of Lucide's names ("list-todo"). Coddy
// asks it for frames with Ask and screen.FrameMethod.
type ModeContribution struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}
