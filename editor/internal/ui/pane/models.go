// Package pane holds what every pane of the reader is made with and scrolls with: its models, the
// note at the bottom, a scrolling list and the size of a bar over it.
package pane

import (
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// Models are what the panes read and act on, handed to each pane when it is made, as Zed hands each
// view its model: the workspace open, the queue slow work runs on, how the window looks, the keys
// of the frame, the note at the bottom, where the keyboard goes, which file is open and which
// projects are in sight. A pane reads them through these pointers, so it sees each change at
// once, and the window passes no call through to them.
type Models struct {
	Workspace  *workspace.Workspace
	Work       *work.Queue
	Appearance *theme.Appearance
	Keys       *frame.Keys
	Toast      *Toast
	Keyboard   *Keyboard
	Opened     *Opened
	Projects   Projects
}
