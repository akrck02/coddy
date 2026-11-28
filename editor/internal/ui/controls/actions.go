package controls

import (
	"github.com/akrck02/coddy/editor/internal/ui/action"
	ui "github.com/akrck02/go-ui"
)

// ActionButton is a tool button that does an action: its icon, its description and key as the
// tip, and on a click what its key does. It tells whether the action ran.
func ActionButton(context *ui.Context, button action.Action, on bool) bool {
	return ToolButton(context, button.Tip(), button.Icon, on) && button.Run(context)
}

// LabelledActionButton is a labelled button that does an action, for one whose icon alone would
// not say what it does. It tells whether the action ran.
func LabelledActionButton(context *ui.Context, button action.Action, label string) bool {
	return LabelledButton(context, button.Tip(), button.Icon, label) && button.Run(context)
}

// ActionItem is a menu's item that does an action, with its key beside it. It tells whether the
// action ran.
func ActionItem(context *ui.Context, item action.Action) bool {
	return context.MenuItem(item.Icon, item.Description, item.Hint()) && item.Run(context)
}
