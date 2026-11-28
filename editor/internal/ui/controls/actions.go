package controls

import (
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	ui "github.com/akrck02/go-ui"
)

// ActionButton is a tool button that does an action: its icon, its description and key as the
// tip, and on a click what its key does. It tells whether the action ran.
func ActionButton(context *ui.Context, button shortcut.Binding, on bool) bool {
	return context.ToolButton(button.Icon, "", button.Tip(), on) && button.Run()
}

// LabelledActionButton is a labelled button that does an action, for one whose icon alone would
// not say what it does. It tells whether the action ran.
func LabelledActionButton(context *ui.Context, button shortcut.Binding, label string) bool {
	return context.ToolButton(button.Icon, label, button.Tip(), false) && button.Run()
}

// ActionItem is a menu's item that does an action, with its key beside it. It tells whether the
// action ran.
func ActionItem(context *ui.Context, item shortcut.Binding) bool {
	return context.MenuItem(item.Icon, item.Description, item.Hint()) && item.Run()
}
