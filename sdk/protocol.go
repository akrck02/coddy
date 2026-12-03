// Package sdk is the protocol between Coddy and its plugins, and what a plugin in Go needs to
// answer it.
//
// A plugin that speaks coddy talks over its program's standard input and output: JSON-RPC 2.0
// messages framed as language servers frame theirs (the jsonrpc package). Coddy asks, the plugin
// answers; a plugin in Go only gives Serve its Handlers:
//
//	func main() {
//		err := sdk.Serve(sdk.Handlers{RunAction: export})
//		if err != nil {
//			log.Fatal(err)
//		}
//	}
//
// Plugins in other languages follow the same messages, described by the types of this package.
package sdk

// TODO(akrck02): initialize could carry Coddy's theme (its name, dark or light, its colours), for
// plugins that make something to be seen; no plugin needs it yet.

// ProtocolVersion is the version of these messages; Coddy leaves off a plugin that answers another.
const ProtocolVersion = 1

// Request is a method of the protocol, typed with what it is asked and what it answers, so Coddy
// and a plugin in Go are held by the compiler to the same messages, as vscode-jsonrpc's
// RequestType holds the Language Server Protocol's. It is only the method's name: it costs nothing.
type Request[Asked, Answer any] string

// The methods Coddy calls.
const (
	// InitializeMethod is the first request.
	InitializeMethod Request[InitializeParams, InitializeResult] = "initialize"
	// RunActionMethod runs an action of the manifest.
	RunActionMethod Request[ActionParams, ActionResult] = "action/run"
)

// InitializeParams is what Coddy says of itself when the plugin starts.
type InitializeParams struct {
	ProtocolVersion int `json:"protocolVersion"`
	// Settings are every setting's value by id (a string, or a bool for a "boolean" setting).
	// A change restarts the program, so a plugin reads them only here.
	Settings map[string]any `json:"settings,omitempty"`
}

// InitializeResult is the plugin's answer to initialize.
type InitializeResult struct {
	ProtocolVersion int `json:"protocolVersion"`
}

// ActionParams says which action to run, and on what.
type ActionParams struct {
	// Action is the action's id, as the manifest declares it.
	Action string `json:"action"`
	// File is the absolute path of the file open.
	File string `json:"file"`
}

// TODO(akrck02): an action could also be given the selection and answer with edits (undone as one
// step) or a file to open; no plugin needs them yet.

// ActionResult is what an action did, for Coddy to show. Both fields are optional.
type ActionResult struct {
	// Note is shown to the person for a few seconds.
	Note string `json:"note,omitempty"`
	// Created is the absolute path of a file the action made, which Coddy offers to open.
	Created string `json:"created,omitempty"`
}

// The methods Coddy calls on a version control plugin. Each runs in the repository's folder;
// paths are relative to it, with forward slashes.
const (
	// BranchMethod answers the name of what is checked out.
	BranchMethod Request[FolderParams, string] = "versionControl/branch"
	// DefaultBaseMethod answers the revision to compare against when the person chose none ("" for
	// none).
	DefaultBaseMethod Request[FolderParams, string] = "versionControl/defaultBase"
	// FilesMethod answers every file it knows and every new one it does not ignore.
	FilesMethod Request[FolderParams, []string] = "versionControl/files"
	// ChangesMethod answers the files changed since the base.
	ChangesMethod Request[CompareParams, []Change] = "versionControl/changes"
	// ReadMethod answers the text of a file at a revision.
	ReadMethod Request[ReadParams, string] = "versionControl/read"
	// DiffMethod answers a changed file's unified diff against the base.
	DiffMethod Request[DiffParams, string] = "versionControl/diff"
)

// LastCommit is the revision Coddy asks for to read the last commit, whatever the version
// control calls it.
const LastCommit = "HEAD"

// FolderParams names the repository asked about.
type FolderParams struct {
	Folder string `json:"folder"`
}

// CompareParams says what changes are measured between: the base, and either the files on disk
// (WorkingTree) or the last commit.
type CompareParams struct {
	Folder      string `json:"folder"`
	Base        string `json:"base"`
	WorkingTree bool   `json:"workingTree"`
}

// Change is a file changed since the base. Status is "A" added, "M" modified, "D" deleted or
// "R" renamed (OldPath is where it was).
type Change struct {
	Status  string `json:"status"`
	Path    string `json:"path"`
	OldPath string `json:"oldPath,omitempty"`
	// Untracked is a new file the version control does not know about yet.
	Untracked bool `json:"untracked,omitempty"`
}

// ReadParams asks for a file's text at a revision (LastCommit for the last commit).
type ReadParams struct {
	Folder   string `json:"folder"`
	Revision string `json:"revision"`
	Path     string `json:"path"`
}

// DiffParams asks for one changed file's diff, measured as CompareParams says.
type DiffParams struct {
	CompareParams
	Path    string `json:"path"`
	OldPath string `json:"oldPath,omitempty"`
}

// VersionControl is what a plugin that contributes a version control answers: each method is
// the handler of the request of its name, given that request's params.
type VersionControl interface {
	Branch(asked FolderParams) (string, error)
	DefaultBase(asked FolderParams) (string, error)
	Files(asked FolderParams) ([]string, error)
	Changes(asked CompareParams) ([]Change, error)
	Read(asked ReadParams) (string, error)
	Diff(asked DiffParams) (string, error)
}

// ModeFrameMethod asks for a frame of a mode's screen. Coddy asks only after input or when the last
// frame asked for another. Its params and result are go-ui's, so the screen package types it, as
// screen.FrameMethod.
const ModeFrameMethod = "mode/frame"

// The methods Coddy calls on a review source plugin. Each runs in the project's folder.
const (
	// ReviewListMethod answers the open pull requests.
	ReviewListMethod Request[FolderParams, []Review] = "review/list"
	// ReviewCommentsMethod answers the comments on the pull request's lines.
	ReviewCommentsMethod Request[ReviewParams, []ReviewComment] = "review/comments"
)

// TODO(akrck02): posting a comment and approving a pull request; the prototype only reads.

// Review is an open pull request. BaseRef is the branch it is to be merged into; HeadRef is what
// Coddy fetches from the repository's remote to read its changes (for GitHub, pull/<id>/head).
type Review struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	BaseRef string `json:"baseRef"`
	HeadRef string `json:"headRef"`
}

// ReviewParams names a pull request of the project in Folder.
type ReviewParams struct {
	Folder string `json:"folder"`
	ID     string `json:"id"`
}

// ReviewComment is a comment on a line of the pull request's version of a file: File is relative
// to the project, Line counts from 1.
type ReviewComment struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Author string `json:"author"`
	Text   string `json:"text"`
}

// ReviewSource is what a plugin that contributes a review source answers: each method is the
// handler of its request, given that request's params.
type ReviewSource interface {
	List(asked FolderParams) ([]Review, error)
	Comments(asked ReviewParams) ([]ReviewComment, error)
}
