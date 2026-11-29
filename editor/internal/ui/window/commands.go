package window

import (
	"fmt"
	"slices"
	"strings"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
)

// place is where a command works: anywhere, in a pane, a dialog, or a file being edited.
type place int

const (
	anywhere place = iota
	inSidebar
	inViewer
	editing
	inFinder
	inSettings
)

// command is an action and its keys as the window keeps them, with what the keys screen says of it.
type command struct {
	shortcut.Binding
	// topic is the section of the keys screen it is listed in, beside its icon
	topic topic
	place place
	// owner is the name of the mode the command is kept to, "" for one that works in every mode
	owner string
	// inDialogs runs the command even while a dialog is open (quitting, the finder's own keys)
	inDialogs bool
	// changed tells whether the profile chosen gave it other keys than Coddy's own
	changed bool
}

// handleKeys runs the first command, in table order, whose key was pressed and that can act now.
func (application *Window) handleKeys(context *ui.Context) bool {
	if application.settingsScreen.Recording() {
		return false // the keys pressed become a command's, in the settings
	}
	dialogOpen := application.ModalOpen() || context.WantsKeyboard()
	typing := application.editing()
	for _, each := range application.commandTable {
		if each.PressedBy(application.keys, typing) && application.answers(each, dialogOpen) {
			each.Do()
			return true
		}
	}
	return false
}

// answers tells whether a command whose key was pressed acts now: the keyboard is where it works,
// a dialog is open only when it works in them, and its action applies.
func (application *Window) answers(each command, dialogOpen bool) bool {
	if dialogOpen && !each.inDialogs {
		return false
	}
	return application.isIn(each.place) && (each.Applies == nil || each.Applies())
}

// isIn tells whether the keyboard is in a place.
func (application *Window) isIn(where place) bool {
	switch where {
	case inSidebar:
		return application.focus == sidebarPane
	case inViewer:
		return application.focus == viewerPane && !application.editing()
	case editing:
		return application.editing()
	case inFinder:
		return application.finder.Open
	case inSettings:
		return application.settingsScreen.Open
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
func (application *Window) paneCommands() []command {
	var result []command
	for _, binding := range application.finder.Bindings() {
		binding.ID = "finder-" + binding.ID
		result = append(result, command{Binding: binding, topic: topicFinding, place: inFinder, inDialogs: true})
	}
	for _, binding := range application.settingsScreen.Bindings() {
		result = append(result, command{Binding: binding, topic: topicWindow, place: inSettings, inDialogs: true})
	}
	for _, binding := range application.viewer.CaretBindings(application) {
		result = append(result, command{Binding: binding, topic: topicCaret, place: editing})
	}
	for _, binding := range application.viewer.EditingBindings(application) {
		result = append(result, command{Binding: binding, topic: topicEditing, place: editing})
	}
	return result
}

// windowCommands are the window's own keys, in the order they are tried. The help lists them.
func (application *Window) windowCommands() []command {
	return slices.Concat(application.editingCommands(), application.generalCommands(), application.findingCommands(),
		application.projectCommands(), application.changeCommands(), application.viewCommands(),
		application.codeCommands(), application.sidebarCommands(), application.viewerCommands())
}

// editingCommands are the keys of a file being edited, and read-only, which keeps it from being edited.
func (application *Window) editingCommands() []command {
	return []command{
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "stop-editing", Icon: "pencil-off", Description: "Stop editing: the sidebar takes the keyboard",
			Do: func() { application.focus = sidebarPane }}, Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers()}}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "save", Icon: "save", Description: "Save",
			Do: func() { application.save() }}, Keys: keys("Command+S")}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "undo", Icon: "undo-2", Description: "Undo",
			Do: func() { application.viewer.Apply(application, func(buffer *text.Buffer) { buffer.Undo() }) }}, Keys: keys("Command+Z")}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "redo", Icon: "redo-2", Description: "Redo",
			Do: func() { application.viewer.Apply(application, func(buffer *text.Buffer) { buffer.Redo() }) }}, Keys: keys("Command+Shift+Z")}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "cut", Icon: "scissors", Description: "Cut",
			Do: func() { application.clipboardEdit(application.frame, cutting) }}, Keys: keys("Command+X")}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "copy", Icon: "copy", Description: "Copy",
			Do: func() { application.clipboardEdit(application.frame, copying) }}, Keys: keys("Command+C")}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "paste", Icon: "clipboard", Description: "Paste",
			Do: func() { application.clipboardEdit(application.frame, pasting) }}, Keys: keys("Command+V")}},
		{topic: topicEditing, place: editing, Binding: shortcut.Binding{Action: action.Action{ID: "select-all", Icon: "text-select", Description: "Select all",
			Do: func() { application.viewer.Apply(application, func(buffer *text.Buffer) { buffer.SelectAll() }) }}, Keys: keys("Command+A")}},
		{topic: topicEditing, Binding: shortcut.Binding{Action: action.Action{ID: "read-only", Icon: "lock", Description: "Read-only: files are only read, or can be edited",
			Do: func() { application.setReadOnly(!application.settings.ReadOnly) }}, Keys: keys("Command+Shift+L")}},
	}
}

// generalCommands are the window's own keys: quitting, the whole screen, the panes, the settings.
func (application *Window) generalCommands() []command {
	return []command{
		{topic: topicWindow, inDialogs: true, Binding: shortcut.Binding{Action: action.Action{ID: "quit", Icon: "log-out", Description: "Quit",
			Do: application.quit}, Keys: keys("Command+Q")}},
		{topic: topicWindow, inDialogs: true, Binding: shortcut.Binding{Action: action.Action{ID: "full-screen", Icon: "maximize", Description: "The whole screen, or a window again",
			Do: func() { application.frame.SetFullscreen(!application.frame.Fullscreen()) }}, Keys: keys("F11")}},
		{topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "toggle-sidebar", Icon: "panel-left", Description: "Hide the sidebar, the file taking its room, or show it again",
			Do: application.toggleSidebar}, Keys: keys("Command+Shift+E")}},
		{topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "switch-pane", Icon: "arrow-left-right", Description: "Move between the sidebar and the file",
			Do: application.toggleFocus}, Keys: []shortcut.Press{shortcut.Chord("Tab").WithAnyModifiers(), shortcut.Chord("Command+Tab")}}},
		{topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "show-keys", Icon: "keyboard", Description: "These keys",
			Do: func() { application.settingsScreen.Toggle(settings.Keys) }}, Keys: keys("F1")}},
		{topic: topicWindow, Binding: shortcut.Binding{Action: action.Action{ID: "show-settings", Icon: "settings", Description: "Settings",
			Do: func() { application.settingsScreen.Toggle(settings.Appearance) }}, Keys: keys("Command+,")}},
	}
}

// findingCommands are the keys that find files and texts.
func (application *Window) findingCommands() []command {
	return []command{
		{topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "find-text-in-project", Icon: "file-text", Description: "Find a text in the files of the project you are in",
			Do: application.findInProject}, Keys: keys("Command+F")}},
		{topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "find-text", Icon: "text-search", Description: "Find a text in the files of every project",
			Do: func() { application.finder.Show(finder.ContentScope) }}, Keys: keys("Command+Shift+F")}},
		{topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "filter-sidebar", Icon: "list-filter", Description: "Filter the projects and files the sidebar lists (Enter goes to them)",
			Do: func() {
				application.sidebar.FilterAsked = true
				application.focus = sidebarPane
			}}, Keys: keys("Alt+F")}},
		{topic: topicFinding, Binding: shortcut.Binding{Action: action.Action{ID: "find-file", Icon: "search", Description: "Find a file by its name, in any project",
			Do: func() { application.finder.Show(finder.NamesScope) }}, Keys: keys("Shift twice")}},
	}
}

// projectCommands are the keys that open, read again, enter and leave projects.
func (application *Window) projectCommands() []command {
	return []command{
		{topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "open-folder", Icon: "folder-open", Description: "Open a repository or a folder of repositories",
			Do: application.OpenFolder}, Keys: keys("Command+O")}},
		{topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "reload", Icon: "refresh-cw", Description: "Read every project again",
			Do: func() {
				application.reloadAll()
				application.toast = "Reading the projects again"
			}}, Keys: keys("Command+R")}},
		{topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "leave-project", Icon: "arrow-left", Description: "Back to every project",
			Applies: func() bool { return application.sidebar.Entered != "" }, Do: func() {
				application.sidebar.Leave(application)
				application.focus = sidebarPane
			}}, Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers(), shortcut.Chord("Backspace").WithAnyModifiers()}}},
		{topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "enter-project", Icon: "log-in", Description: "Enter the project: the sidebar lists only its tree",
			Do: application.enterCurrentProject}, Keys: keys("Command+E")}},
		{topic: topicProjects, Binding: shortcut.Binding{Action: action.Action{ID: "copy-path", Icon: "clipboard-copy", Description: "Copy the open file's path",
			Do: func() { application.copyPath(application.frame) }}, Keys: keys("Command+Shift+C")}},
	}
}

// changeCommands are the keys that move through the changes and choose what they are compared with.
func (application *Window) changeCommands() []command {
	return []command{
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "choose-base", Icon: "git-branch", Description: "Compare against another branch, tag or commit",
			Do: application.openBaseDialog}, Keys: keys("Command+Shift+B")}},
		// with Shift: macOS's window menu takes ⌘M to minimize
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "next-changed-file", Icon: "file-diff", Description: "Next changed file, across every project",
			Do: func() { application.stepChangedFile(1) }}, Keys: keys("Command+Shift+N")}},
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "previous-changed-file", Icon: "file-diff", Description: "Previous changed file, across every project",
			Do: func() { application.stepChangedFile(-1) }}, Keys: keys("Command+Shift+M")}},
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "next-change", Icon: "diff", Description: "Next change in the file",
			Do: func() { application.viewer.StepHunk(1) }}, Keys: keys("F7")}},
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "previous-change", Icon: "diff", Description: "Previous change in the file",
			Do: func() { application.viewer.StepHunk(-1) }}, Keys: keys("Shift+F7")}},
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "toggle-diff", Icon: "git-compare-arrows", Description: "Diff or the whole file",
			Do: application.toggleView}, Keys: keys("Command+D")}},
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "only-changes", Icon: "filter", Description: "Only the changes, projects and files, or everything (sidebar and finder)",
			Do: func() { application.setOnlyChanged(!application.OnlyChanged()) }}, Keys: keys("Command+Shift+G")}},
		{topic: topicChanges, Binding: shortcut.Binding{Action: action.Action{ID: "working-tree", Icon: "file-pen-line", Description: "Count the changes not committed yet, or only commits",
			Do: func() { application.keepingEdits(application.toggleWorkingTree) }}, Keys: keys("Command+Shift+W")}},
	}
}

// viewCommands are the keys that fold and zoom the file shown.
func (application *Window) viewCommands() []command {
	return []command{
		{topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "toggle-fold", Icon: "fold-vertical", Description: "Fold the unchanged lines, or show them all",
			Do: func() {
				if application.viewer.Mode != viewer.FileView {
					application.viewer.ToggleContext()
				}
			}}, Keys: keys("Command+U")}},
		{topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "fold-all", Icon: "chevrons-down-up", Description: "Fold every unchanged line",
			Do: func() { application.foldUnchanged(true) }}, Keys: keys("Command+Shift+Minus")}},
		{topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "unfold-all", Icon: "chevrons-up-down", Description: "Show every unchanged line",
			Do: func() { application.foldUnchanged(false) }}, Keys: keys("Command+Shift+Plus")}},
		{topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "zoom-in", Icon: "zoom-in", Description: "Larger code (or ⌘ and the wheel over the code)",
			Do: func() { application.viewer.Zoom(1) }}, Keys: keys("Command+Plus")}},
		{topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "zoom-out", Icon: "zoom-out", Description: "Smaller code",
			Do: func() { application.viewer.Zoom(-1) }}, Keys: keys("Command+Minus")}},
		{topic: topicView, Binding: shortcut.Binding{Action: action.Action{ID: "zoom-reset", Icon: "search", Description: "The code at its first size",
			Do: func() { application.viewer.Zoom(0) }}, Keys: keys("Command+0")}},
	}
}

// codeCommands are the keys that follow names: their declaration, their uses, back and forward.
func (application *Window) codeCommands() []command {
	viewerOpen := func() bool { return application.viewer.IsOpen() }
	return []command{
		{topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "find-uses", Icon: "list-tree", Description: "Every use of the name at the caret, or clicked",
			Applies: viewerOpen, Do: application.usesAsked}, Keys: keys("Alt+F7", "Shift+F12")}},
		{topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "go-to-declaration", Icon: "locate", Description: "Go to the declaration of the name at the caret, or clicked, or ⌘-click it; on the declaration, its uses",
			Applies: viewerOpen, Do: application.definitionAsked}, Keys: keys("Command+B", "F12")}},
		{topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "back", Icon: "history", Description: "Back, after following a name",
			Do: func() { application.stepTrail(-1) }}, Keys: keys("Command+[", "Command+Alt+Left")}},
		{topic: topicCode, Binding: shortcut.Binding{Action: action.Action{ID: "forward", Icon: "history", Description: "Forward, after going back",
			Do: func() { application.stepTrail(1) }}, Keys: keys("Command+]", "Command+Alt+Right")}},
	}
}

// sidebarCommands are the keys that move through the sidebar's rows.
func (application *Window) sidebarCommands() []command {
	hasRows := func() bool { return len(application.sidebar.Rows) > 0 }
	return []command{
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-next", Icon: "arrow-down", Description: "Select the next row",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, 1) }}, Keys: repeating("Down")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-previous", Icon: "arrow-up", Description: "Select the row before",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, -1) }}, Keys: repeating("Up")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-page-down", Icon: "chevrons-down", Description: "Select a page of rows down",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, application.sidebar.PageRows()) }}, Keys: repeating("PageDown")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-page-up", Icon: "chevrons-up", Description: "Select a page of rows up",
			Applies: hasRows, Do: func() { application.sidebar.MoveSelection(application, -application.sidebar.PageRows()) }}, Keys: repeating("PageUp")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-first", Icon: "arrow-up-to-line", Description: "Select the first row",
			Applies: hasRows, Do: func() { application.sidebar.SelectRow(application, 0) }}, Keys: keys("Home")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-last", Icon: "arrow-down-to-line", Description: "Select the last row",
			Applies: hasRows, Do: func() { application.sidebar.SelectRow(application, len(application.sidebar.Rows)-1) }}, Keys: keys("End")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-expand", Icon: "folder-open", Description: "Open a folder, or go into it",
			Applies: hasRows, Do: func() { application.sidebar.ExpandSelected(application) }}, Keys: repeating("Right")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-collapse", Icon: "folder", Description: "Close a folder, or go to its parent",
			Applies: hasRows, Do: func() { application.sidebar.CollapseSelected(application) }}, Keys: repeating("Left")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-open", Icon: "corner-down-left", Description: "Open the row and move to it: a file, a folder, or enter a project",
			Applies: hasRows, Do: func() { application.sidebar.OpenSelected(application, true) }}, Keys: keys("Enter")}},
		{topic: topicProjects, place: inSidebar, Binding: shortcut.Binding{Action: action.Action{ID: "sidebar-show", Icon: "eye", Description: "Show the row, the keyboard staying in the sidebar",
			Applies: hasRows, Do: func() { application.sidebar.OpenSelected(application, false) }}, Keys: keys("Space")}},
	}
}

// viewerCommands are the keys that scroll the file shown.
func (application *Window) viewerCommands() []command {
	return []command{
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-down", Icon: "arrow-down", Description: "Scroll a line down",
			Do: func() { application.viewer.ScrollLines(1) }}, Keys: repeating("Down")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-up", Icon: "arrow-up", Description: "Scroll a line up",
			Do: func() { application.viewer.ScrollLines(-1) }}, Keys: repeating("Up")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-page-up", Icon: "chevrons-up", Description: "Scroll a page up",
			Do: func() { application.viewer.ScrollPages(-1) }}, Keys: repeating("Shift+Space", "PageUp")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-page-down", Icon: "chevrons-down", Description: "Scroll a page down",
			Do: func() { application.viewer.ScrollPages(1) }}, Keys: repeating("Space", "PageDown")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-to-top", Icon: "arrow-up-to-line", Description: "Go to the top",
			Do: application.viewer.ScrollToStart}, Keys: keys("Home")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-to-bottom", Icon: "arrow-down-to-line", Description: "Go to the bottom",
			Do: application.viewer.ScrollToEnd}, Keys: keys("End")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-right", Icon: "arrow-right", Description: "Scroll right",
			Do: func() { application.viewer.ScrollSideways(1) }}, Keys: repeating("Right")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "scroll-left", Icon: "arrow-left", Description: "Scroll left",
			Do: func() { application.viewer.ScrollSideways(-1) }}, Keys: repeating("Left")}},
		{topic: topicView, place: inViewer, Binding: shortcut.Binding{Action: action.Action{ID: "open-fold", Icon: "unfold-vertical", Description: "Open a fold in sight",
			Do: application.viewer.OpenFoldInSight}, Keys: keys("Enter")}},
	}
}

// foldUnchanged folds every unchanged line of the diff, or shows them all.
func (application *Window) foldUnchanged(fold bool) {
	if application.viewer.Mode != viewer.FileView && application.viewer.Unfolded() == fold {
		application.viewer.ToggleContext()
	}
}

// modeCommands are the keys that turn the modes on: ⌘1 to ⌘9, the first nine, and ⌘⇧0 the next.
func (application *Window) modeCommands() []command {
	var result []command
	for index, each := range application.modes {
		if index >= 9 {
			break // the number keys run out; the rail and ⌘⇧0 still reach the rest
		}
		chosen := each
		result = append(result, command{topic: topicModes, Binding: shortcut.Binding{Action: action.Action{ID: "mode-" + modeID(chosen), Icon: chosen.Icon(), Description: chosen.Name() + " mode",
			Do: func() { application.setMode(chosen) }}, Keys: keys(fmt.Sprint("Command+", index+1))}})
	}
	return append(result, command{topic: topicModes, Binding: shortcut.Binding{Action: action.Action{ID: "next-mode", Icon: "repeat", Description: "The next mode",
		Do: func() { application.nextMode() }}, Keys: keys("Command+Shift+0")}})
}

// modesOwnCommands are the keys the modes declare, each kept to its mode, its ID named after it.
func (application *Window) modesOwnCommands() []command {
	var result []command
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
			result = append(result, command{Binding: binding, topic: topicModes, owner: owner.Name()})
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
	return application.Binding(application.ownPrefix + id)
}

// ownCommands are the keys of the mode on that are kept to it.
func (application *Window) ownCommands() []command {
	var own []command
	for _, each := range application.modesOwnCommands() {
		if each.owner == application.mode.Name() {
			own = append(own, each)
		}
	}
	return own
}

// allCommands are every command in the order tried, made when the modes start or a key changes.
func (application *Window) allCommands() []command { return application.commandTable }
