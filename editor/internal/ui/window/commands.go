package window

import (
	"fmt"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/settings/keymap"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut/keyprofile"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
	platform "github.com/akrck02/go-ui/window"
)

// The places a command works in, besides shortcut.Anywhere: a pane, a dialog, or a file being edited.
const (
	inSidebar shortcut.Place = iota + 1
	inViewer
	editing
	inFinder
	inSettings
)

// handleKeys runs the first command, in table order, whose key was pressed and that can act now.
func (application *Window) handleKeys(context *ui.Context) bool {
	if application.settingsScreen.Recording() {
		return false // the keys pressed become a command's, in the settings
	}
	here := keyboardPlace{focus: application.keyboard.Focus, typing: application.keyboard.Types(application.viewer.Editable()),
		finder: application.finder.Open, settings: application.settingsScreen.Open,
		covered: application.keyboard.Covered() || context.WantsKeyboard()}
	pressed, found := application.commands.Pressed(application.keys, here.typing, func(each shortcut.Command) bool {
		return here.answers(each)
	})
	if found {
		pressed.Do()
	}
	return found
}

// keyboardPlace is where the keyboard is in a frame, for the commands to answer: the pane it is
// in, whether it types in a file, which dialog is open, and whether one covers the window.
type keyboardPlace struct {
	focus                             pane.Focus
	typing, finder, settings, covered bool
}

// answers tells whether a command whose key was pressed acts now: the keyboard is where it works,
// a dialog covers the window only when it works in them, and its action applies.
func (here keyboardPlace) answers(each shortcut.Command) bool {
	if here.covered && !each.InDialogs {
		return false
	}
	return here.isIn(each.Place) && (each.Applies == nil || each.Applies())
}

// isIn tells whether the keyboard is in a place.
func (here keyboardPlace) isIn(where shortcut.Place) bool {
	switch where {
	case inSidebar:
		return here.focus == pane.SidebarFocus
	case inViewer:
		return here.focus == pane.ViewerFocus && !here.typing
	case editing:
		return here.typing
	case inFinder:
		return here.finder
	case inSettings:
		return here.settings
	}
	return true
}

// keys are presses of chords, written as a profile writes them.
func keys(chords ...string) []shortcut.Press {
	presses := make([]shortcut.Press, len(chords))
	for index, chord := range chords {
		presses[index] = shortcut.Chord(chord)
	}
	return presses
}

// repeating are presses of chords that run again while their key is held, as moving through rows.
func repeating(chords ...string) []shortcut.Press {
	presses := keys(chords...)
	for index := range presses {
		presses[index].Repeats = true
	}
	return presses
}

// paneCommands are the keys the finder, the settings and the editor declare, each in its place.
func paneCommands(application *Window) []shortcut.Command {
	var result []shortcut.Command
	for _, binding := range application.finder.Bindings() {
		binding.ID = "finder-" + binding.ID
		result = append(result, shortcut.Command{Binding: binding, Topic: topicFinding, Place: inFinder, InDialogs: true})
	}
	for _, binding := range application.settingsScreen.Bindings() {
		result = append(result, shortcut.Command{Binding: binding, Topic: topicWindow, Place: inSettings, InDialogs: true})
	}
	for _, binding := range application.viewer.CaretBindings() {
		result = append(result, shortcut.Command{Binding: binding, Topic: topicCaret, Place: editing})
	}
	for _, binding := range application.viewer.EditingBindings() {
		result = append(result, shortcut.Command{Binding: binding, Topic: topicEditing, Place: editing})
	}
	return result
}

// windowCommands are the window's own keys, in the order they are tried. The help lists them.
func windowCommands(application *Window) []shortcut.Command {
	return slices.Concat(editingCommands(application), generalCommands(application), findingCommands(application),
		projectCommands(application), changeCommands(application), viewCommands(application),
		codeCommands(application), sidebarCommands(application), viewerCommands(application))
}

// editingCommands are the keys of a file being edited, and read-only, which keeps it from being edited.
func editingCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "stop-editing", Icon: "pencil-off", Description: "Stop editing: the sidebar takes the keyboard",
			Do: func() { application.keyboard.Focus = pane.SidebarFocus }}, Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers()}}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "save", Icon: "save", Description: "Save",
			Do: func() { application.edits.save() }}, Keys: keys("Command+S")}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "undo", Icon: "undo-2", Description: "Undo",
			Do: func() { application.viewer.Apply(func(buffer *text.Buffer) { buffer.Undo() }) }}, Keys: keys("Command+Z")}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "redo", Icon: "redo-2", Description: "Redo",
			Do: func() { application.viewer.Apply(func(buffer *text.Buffer) { buffer.Redo() }) }}, Keys: keys("Command+Shift+Z")}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "cut", Icon: "scissors", Description: "Cut",
			Do: func() { clipboardEdit(application.frame, &application.viewer, cutting) }}, Keys: keys("Command+X")}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "copy", Icon: "copy", Description: "Copy",
			Do: func() { clipboardEdit(application.frame, &application.viewer, copying) }}, Keys: keys("Command+C")}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "paste", Icon: "clipboard", Description: "Paste",
			Do: func() { clipboardEdit(application.frame, &application.viewer, pasting) }}, Keys: keys("Command+V")}},
		{Topic: topicEditing, Place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "select-all", Icon: "text-select", Description: "Select all",
			Do: func() { application.viewer.Apply(func(buffer *text.Buffer) { buffer.SelectAll() }) }}, Keys: keys("Command+A")}},
		{Topic: topicEditing, Binding: shortcut.Binding{Action: action.Action{ID: "read-only", Icon: "lock", Description: "Read-only: files are only read, or can be edited",
			Do: func() { application.setReadOnly(!application.keyboard.ReadOnly) }}, Keys: keys("Command+Shift+L")}},
	}
}

// generalCommands are the window's own keys: quitting, the whole screen, the panes, the settings.
func generalCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicWindow, InDialogs: true, Binding: shortcut.Binding{Action: action.Action{ID: "quit", Icon: "log-out", Description: "Quit",
			Do: func() { application.edits.keep(platform.Quit) }}, Keys: keys("Command+Q")}},
		{Topic: topicWindow, InDialogs: true, Binding: shortcut.Binding{Action: action.Action{ID: "full-screen", Icon: "maximize", Description: "The whole screen, or a window again",
			Do: func() { application.frame.SetFullscreen(!application.frame.Fullscreen()) }}, Keys: keys("F11")}},
		{Topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "toggle-sidebar", Icon: "panel-left", Description: "Hide the sidebar, the file taking its room, or show it again",
			Do: func() { application.sidebarFold.toggle(&application.keyboard.Focus, application.viewer.IsOpen()) }}, Keys: keys("Command+Shift+E")}},
		{Topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "switch-pane", Icon: "arrow-left-right", Description: "Move between the sidebar and the file",
			Do: func() { application.keyboard.Toggle(application.viewer.IsOpen()) }}, Keys: []shortcut.Press{shortcut.Chord("Tab").WithAnyModifiers(), shortcut.Chord("Command+Tab")}}},
		{Topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "show-keys", Icon: "keyboard", Description: "These keys",
			Do: func() { application.settingsScreen.Toggle(settings.Keys) }}, Keys: keys("F1")}},
		{Topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "show-settings", Icon: "settings", Description: "Settings",
			Do: func() { application.settingsScreen.Toggle(settings.Appearance) }}, Keys: keys("Command+,")}},
	}
}

// findingCommands are the keys that find files and texts.
func findingCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "find-text-in-project", Icon: "file-text", Description: "Find a text in the files of the project you are in",
			Do: application.projects.findIn}, Keys: keys("Command+F")}},
		{Topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "find-text", Icon: "text-search", Description: "Find a text in the files of every project",
			Do: func() { application.finder.Show(finder.ContentScope) }}, Keys: keys("Command+Shift+F")}},
		{Topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "filter-sidebar", Icon: "list-filter", Description: "Filter the projects and files the sidebar lists (Enter goes to them)",
			Do: func() {
				application.sidebar.FilterAsked = true
				application.keyboard.Focus = pane.SidebarFocus
			}}, Keys: keys("Alt+F")}},
		{Topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "find-file", Icon: "search", Description: "Find a file by its name, in any project",
			Do: func() { application.finder.Show(finder.NamesScope) }}, Keys: keys("Shift twice")}},
	}
}

// projectCommands are the keys that open, read again, enter and leave projects.
func projectCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "open-folder", Icon: "folder-open", Description: "Open a repository or a folder of repositories",
			Do: application.projects.OpenFolder}, Keys: keys("Command+O")}},
		{Topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "reload", Icon: "refresh-cw", Description: "Read every project again",
			Do: func() {
				application.projects.reloadAll()
				application.toast.Say("Reading the projects again")
			}}, Keys: keys("Command+R")}},
		{Topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "leave-project", Icon: "arrow-left", Description: "Back to every project",
			Applies: func() bool { return application.sidebar.Entered != "" }, Do: func() {
				application.sidebar.Leave(application)
				application.keyboard.Focus = pane.SidebarFocus
			}}, Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers(), shortcut.Chord("Backspace").WithAnyModifiers()}}},
		{Topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "enter-project", Icon: "log-in", Description: "Enter the project: the sidebar lists only its tree",
			Do: application.enterCurrentProject}, Keys: keys("Command+E")}},
		{Topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "copy-path", Icon: "clipboard-copy", Description: "Copy the open file's path",
			Do: func() { copyPath(application.frame, &application.viewer, &application.toast) }}, Keys: keys("Command+Shift+C")}},
	}
}

// changeCommands are the keys that move through the changes and choose what they are compared with.
func changeCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "choose-base", Icon: "git-branch", Description: "Compare against another branch, tag or commit",
			Do: func() { application.base.open(application.ShownProject()) }}, Keys: keys("Command+Shift+B")}},
		// with Shift: macOS's window menu takes ⌘M to minimize
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "next-changed-file", Icon: "file-diff", Description: "Next changed file, across every project",
			Do: func() { application.stepChangedFile(1) }}, Keys: keys("Command+Shift+N")}},
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "previous-changed-file", Icon: "file-diff", Description: "Previous changed file, across every project",
			Do: func() { application.stepChangedFile(-1) }}, Keys: keys("Command+Shift+M")}},
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "next-change", Icon: "diff", Description: "Next change in the file",
			Do: func() { application.viewer.List.StepTo(application.viewer.Hunks, 1) }}, Keys: keys("F7")}},
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "previous-change", Icon: "diff", Description: "Previous change in the file",
			Do: func() { application.viewer.List.StepTo(application.viewer.Hunks, -1) }}, Keys: keys("Shift+F7")}},
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "toggle-diff", Icon: "git-compare-arrows", Description: "Diff or the whole file",
			Do: func() { toggleView(&application.viewer) }}, Keys: keys("Command+D")}},
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "only-changes", Icon: "filter", Description: "Only the changes, projects and files, or everything (sidebar and finder)",
			Do: func() { application.projects.setOnlyChanged(!application.sidebar.OnlyChanged()) }}, Keys: keys("Command+Shift+G")}},
		{Topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "working-tree", Icon: "file-pen-line", Description: "Count the changes not committed yet, or only commits",
			Do: func() { application.edits.keep(application.projects.toggleWorkingTree) }}, Keys: keys("Command+Shift+W")}},
	}
}

// viewCommands are the keys that fold and zoom the file shown.
func viewCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "toggle-fold", Icon: "fold-vertical", Description: "Fold the unchanged lines, or show them all",
			Do: func() {
				if application.viewer.Mode != viewer.FileView {
					application.viewer.ToggleContext()
				}
			}}, Keys: keys("Command+U")}},
		{Topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "fold-all", Icon: "chevrons-down-up", Description: "Fold every unchanged line",
			Do: func() { foldUnchanged(&application.viewer, true) }}, Keys: keys("Command+Shift+Minus")}},
		{Topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "unfold-all", Icon: "chevrons-up-down", Description: "Show every unchanged line",
			Do: func() { foldUnchanged(&application.viewer, false) }}, Keys: keys("Command+Shift+Plus")}},
		{Topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "zoom-in", Icon: "zoom-in", Description: "Larger code (or ⌘ and the wheel over the code)",
			Do: func() { application.viewer.Zoom(1) }}, Keys: keys("Command+Plus")}},
		{Topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "zoom-out", Icon: "zoom-out", Description: "Smaller code",
			Do: func() { application.viewer.Zoom(-1) }}, Keys: keys("Command+Minus")}},
		{Topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "zoom-reset", Icon: "search", Description: "The code at its first size",
			Do: func() { application.viewer.Zoom(0) }}, Keys: keys("Command+0")}},
	}
}

// codeCommands are the keys that follow names: their declaration, their uses, back and forward.
func codeCommands(application *Window) []shortcut.Command {
	viewerOpen := func() bool { return application.viewer.IsOpen() }
	return []shortcut.Command{
		{Topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "find-uses", Icon: "list-tree", Description: "Every use of the name at the caret, or clicked",
			Applies: viewerOpen, Do: application.navigator.UsesAsked}, Keys: keys("Alt+F7", "Shift+F12")}},
		{Topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "go-to-declaration", Icon: "locate", Description: "Go to the declaration of the name at the caret, or clicked, or ⌘-click it; on the declaration, its uses",
			Applies: viewerOpen, Do: application.navigator.DefinitionAsked}, Keys: keys("Command+B", "F12")}},
		{Topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "back", Icon: "history", Description: "Back, after following a name",
			Do: func() { application.navigator.StepTrail(-1) }}, Keys: keys("Command+[", "Command+Alt+Left")}},
		{Topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "forward", Icon: "history", Description: "Forward, after going back",
			Do: func() { application.navigator.StepTrail(1) }}, Keys: keys("Command+]", "Command+Alt+Right")}},
	}
}

// sidebarCommands are the keys that move through the sidebar's rows.
func sidebarCommands(application *Window) []shortcut.Command {
	hasRows := func() bool { return len(application.sidebar.Rows) > 0 }
	return []shortcut.Command{
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-next", Icon: "arrow-down", Description: "Select the next row",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, 1) }}, Keys: repeating("Down")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-previous", Icon: "arrow-up", Description: "Select the row before",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, -1) }}, Keys: repeating("Up")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-page-down", Icon: "chevrons-down", Description: "Select a page of rows down",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, application.sidebar.PageRows()) }}, Keys: repeating("PageDown")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-page-up", Icon: "chevrons-up", Description: "Select a page of rows up",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, -application.sidebar.PageRows()) }}, Keys: repeating("PageUp")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-first", Icon: "arrow-up-to-line", Description: "Select the first row",
			Applies: hasRows, Do: func() { application.sidebar.SelectRow(application, 0) }}, Keys: keys("Home")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-last", Icon: "arrow-down-to-line", Description: "Select the last row",
			Applies: hasRows, Do: func() { application.sidebar.SelectRow(application, len(application.sidebar.Rows)-1) }}, Keys: keys("End")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-expand", Icon: "folder-open", Description: "Open a folder, or go into it",
			Applies: hasRows, Do: func() { application.sidebar.ExpandSelected(application) }}, Keys: repeating("Right")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-collapse", Icon: "folder", Description: "Close a folder, or go to its parent",
			Applies: hasRows, Do: func() { application.sidebar.CollapseSelected(application) }}, Keys: repeating("Left")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-open", Icon: "corner-down-left", Description: "Open the row and move to it: a file, a folder, or enter a project",
			Applies: hasRows, Do: func() { application.sidebar.OpenSelected(application, true) }}, Keys: keys("Enter")}},
		{Topic: topicProjects, Place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-show", Icon: "eye", Description: "Show the row, the keyboard staying in the sidebar",
			Applies: hasRows, Do: func() { application.sidebar.OpenSelected(application, false) }}, Keys: keys("Space")}},
	}
}

// viewerCommands are the keys that scroll the file shown.
func viewerCommands(application *Window) []shortcut.Command {
	return []shortcut.Command{
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-down", Icon: "arrow-down", Description: "Scroll a line down",
			Do: func() { application.viewer.List.ScrollRows(1) }}, Keys: repeating("Down")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-up", Icon: "arrow-up", Description: "Scroll a line up",
			Do: func() { application.viewer.List.ScrollRows(-1) }}, Keys: repeating("Up")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-page-up", Icon: "chevrons-up", Description: "Scroll a page up",
			Do: func() { application.viewer.List.ScrollPages(-1) }}, Keys: repeating("Shift+Space", "PageUp")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-page-down", Icon: "chevrons-down", Description: "Scroll a page down",
			Do: func() { application.viewer.List.ScrollPages(1) }}, Keys: repeating("Space", "PageDown")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-to-top", Icon: "arrow-up-to-line", Description: "Go to the top",
			Do: application.viewer.List.ScrollToStart}, Keys: keys("Home")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-to-bottom", Icon: "arrow-down-to-line", Description: "Go to the bottom",
			Do: application.viewer.List.ScrollToEnd}, Keys: keys("End")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-right", Icon: "arrow-right", Description: "Scroll right",
			Do: func() { application.viewer.ScrollSideways(1) }}, Keys: repeating("Right")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-left", Icon: "arrow-left", Description: "Scroll left",
			Do: func() { application.viewer.ScrollSideways(-1) }}, Keys: repeating("Left")}},
		{Topic: topicView, Place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "open-fold", Icon: "unfold-vertical", Description: "Open a fold in sight",
			Do: application.viewer.OpenFoldInSight}, Keys: keys("Enter")}},
	}
}

// foldUnchanged folds every unchanged line of the diff, or shows them all.
func foldUnchanged(view *viewer.Viewer, fold bool) {
	if view.Mode != viewer.FileView && view.Unfolded() == fold {
		view.ToggleContext()
	}
}

// modeCommands are the keys that turn the modes on: ⌘1 to ⌘9, the first nine, and ⌘⇧0 the next.
func modeCommands(application *Window) []shortcut.Command {
	var result []shortcut.Command
	for index, each := range application.modes {
		if index >= 9 {
			break // the number keys run out; the rail and ⌘⇧0 still reach the rest
		}
		chosen := each
		result = append(result, shortcut.Command{Topic: topicModes, Binding: shortcut.Binding{Action: action.Action{ID: "mode-" + modeID(chosen), Icon: chosen.Icon(), Description: chosen.Name() + " mode",
			Do: func() { application.setMode(chosen) }}, Keys: keys(fmt.Sprint("Command+", index+1))}})
	}
	return append(result, shortcut.Command{Topic: topicModes, Binding: shortcut.Binding{Action: action.Action{ID: "next-mode", Icon: "repeat", Description: "The next mode",
		Do: func() { application.setMode(nextMode(application.modes, application.mode)) }}, Keys: keys("Command+Shift+0")}})
}

// modesOwnCommands are the keys the modes declare, each kept to its mode, its ID named after it.
func modesOwnCommands(application *Window) []shortcut.Command {
	var result []shortcut.Command
	for _, each := range application.modes {
		owner := each
		keyed, hasKeys := each.(mode.WithBindings)
		if !hasKeys {
			continue // checked once: the actions are listed when the modes start
		}
		for _, binding := range keyed.Bindings() {
			own := binding.Applies
			binding.ID = modeID(owner) + "-" + binding.ID
			if binding.Icon == "" {
				binding.Icon = owner.Icon()
			}
			binding.Applies = func() bool { return application.mode == owner && (own == nil || own()) }
			result = append(result, shortcut.Command{Binding: binding, Topic: topicModes, Owner: owner.Name()})
		}
	}
	return result
}

// modeID is a mode's name as an id of its commands: "Review" is "review", "Uses of" is "uses-of".
func modeID(each mode.Mode) string {
	return strings.ToLower(strings.Join(strings.Fields(each.Name()), "-"))
}

// OwnBinding is an action the mode on declared, with the keys of the profile chosen.
func (application *Window) OwnBinding(id string) shortcut.Binding {
	return bindingOf(&application.commands, application.ownPrefix+id) // called directly, the name stays on the stack
}

// The topics are the sections of the keys screen a command is listed in, in the order they show.
const (
	topicProjects = iota
	topicFinding
	topicChanges
	topicCode
	topicEditing
	topicCaret
	topicView
	topicWindow
	topicModes
)

// topics are each topic's title and icon on the keys screen, in the order the sections show; the
// editing and the caret's keys work wherever a file is edited.
var topics = []keymap.Topic{
	topicProjects: {Title: "Projects and files", Icon: "folder-tree"},
	topicFinding:  {Title: "Finding", Icon: "search"},
	topicChanges:  {Title: "Changes and review", Icon: "git-compare"},
	topicCode:     {Title: "Code", Icon: "code"},
	topicEditing:  {Title: "Editing", Icon: "pencil", Anywhere: true},
	topicCaret:    {Title: "Moving the caret", Icon: "text-cursor-input", Anywhere: true},
	topicView:     {Title: "View", Icon: "eye"},
	topicWindow:   {Title: "Window", Icon: "app-window"},
	topicModes:    {Title: "Modes", Icon: "layers"},
}

// placeNames say where a command works, when not anywhere, beside it on the keys screen.
var placeNames = map[shortcut.Place]string{inSidebar: "In the sidebar", inViewer: "In the file", editing: "While editing", inFinder: "In the finder", inSettings: "In the settings"}

// loadKeyProfiles reads the person's profiles of keys, chooses the one the settings name, if it
// is there, and makes the commands with its keys. A profile that cannot be read is told, and left out.
func loadKeyProfiles(application *Window) shortcut.Keymap {
	profiles, problems := keyprofile.LoadProfiles(application.settings.keymapsFolder(), application.settings.KeyProfile)
	for _, problem := range problems {
		application.tell(problem)
	}
	keymap, err := shortcut.NewKeymap(profiles, func() []shortcut.Command { return listCommands(application) })
	if err != nil {
		application.toast.Say(err.Error()) // TestEveryCommandHasAnIdOfItsOwn keeps this from happening
	}
	return keymap
}

// keymapsFolder is where the profiles of keys are kept.
func (settings Settings) keymapsFolder() string {
	if settings.KeymapsFolder != "" {
		return settings.KeymapsFolder
	}
	return keyprofile.Folder()
}

// listCommands are the window's commands with Coddy's keys: the mode's own first, then the
// panes', then the window's.
func listCommands(application *Window) []shortcut.Command {
	var commands []shortcut.Command
	for _, group := range [][]shortcut.Command{modesOwnCommands(application), paneCommands(application),
		windowCommands(application), modeCommands(application)} {
		commands = append(commands, group...)
	}
	return commands
}

// Action is the action of an ID, making the window the action.Catalog its keys, buttons, menu and
// callers by name run actions through.
func (application *Window) Action(id string) (action.Action, bool) {
	return application.commands.Action(id)
}

// bindingOf is the action of an ID with the chosen profile's keys, applying wherever the keyboard
// is. An ID that names no action is a mistake the screen's tests find.
func bindingOf(commands *shortcut.Keymap, id string) shortcut.Binding {
	command, known := commands.Command(id)
	if !known {
		panic("window: no action is called " + id)
	}
	return command.Binding
}

// keySections are every command, by topic, with the keys of the profile chosen, for the keys
// screen; a double click, which selects a word, closes the caret's section.
func keySections(commands *shortcut.Keymap) []keymap.Section {
	sections := keymap.Sections(topics, commands.Commands(), placeNames)
	// the mouse is no action, but listed so the section is whole; it cannot change
	sections[topicCaret].Rows = append(sections[topicCaret].Rows, keymap.Row{Icon: "text-select", Description: "Select a word", Keys: []string{"Double click"}})
	return sections
}
