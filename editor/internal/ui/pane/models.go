package pane

import (
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// Models are what the panes read and act on, handed to each pane when it is made, as Zed hands each
// view its model: the workspace open, the queue slow work runs on, how the window looks, the keys
// of the frame and the note at the bottom. A pane reads them through these pointers, so it sees
// each change at once, and the window passes no call through to them.
type Models struct {
	Workspace  *workspace.Workspace
	Work       *work.Queue
	Appearance *theme.Appearance
	Keys       *Keys
	Toast      *Toast
}
