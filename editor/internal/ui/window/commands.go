package window

import (
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/settings"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	ui "github.com/akrck02/go-ui"
)

// place is where a command works: anywhere in the window, in the pane with the keyboard, in the
// finder or the settings, or in a file being edited, where the keys that type a character type it.
type place int

const (
	anywhere place = iota
	inSidebar
	inViewer
	editing
	inFinder
	inSettings
)

// command is an action of the keys as the window keeps it: the action, and what the keys screen
// says of it (its topic, where it works, the mode it is kept to).
type command struct {
	shortcut.Action
	// topic is the section of the keys screen it is listed in, beside its icon
	topic topic
	place place
	// owner is the name of the mode the command is kept to, "" for one that works in every mode
	owner string
	// inDialogs runs the command even while a dialog is open (quitting, the finder's own keys)
	inDialogs bool
}

// handleKeys runs the action the frame's keys ask for: the first one, in the order of the table,
// whose key was pressed and that can act now, and tells whether one ran.
func (application *Window) handleKeys(context *ui.Context) bool {
	if application.settingsScreen.Recording() {
		return false // the keys pressed become a command's, in the settings
	}
	application.dialogOpen = application.ModalOpen() || context.WantsKeyboard()
	action, pressed := shortcut.Pressed(application.keys, application.actions, application.editing())
	if pressed {
		action.Do(context)
	}
	return pressed
}

// applying is a command's action as the table runs it: only where the command works, and while
// a dialog is open only when it works in dialogs.
func (application *Window) applying(each command) command {
	own := each.Applies
	each.Applies = func() bool {
		if application.dialogOpen && !each.inDialogs {
			return false
		}
		return application.isIn(each.place) && (own == nil || own())
	}
	return each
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

// editing tells whether the keyboard is in a file being edited: the whole file, in the viewer, and
// not read-only.
func (application *Window) editing() bool {
	return !application.settings.ReadOnly && application.focus == viewerPane && application.viewer.Editable()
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

// paneCommands are the keys of the panes and dialogs that declare their own: the finder's, the
// settings', and the editor's, in the place each works.
func (application *Window) paneCommands() []command {
	var result []command
	for _, action := range application.finder.Actions() {
		action.ID = "finder-" + action.ID
		result = append(result, command{Action: action, topic: topicFinding, place: inFinder, inDialogs: true})
	}
	for _, action := range application.settingsScreen.Actions() {
		result = append(result, command{Action: action, topic: topicWindow, place: inSettings, inDialogs: true})
	}
	for _, action := range application.viewer.CaretActions(application) {
		result = append(result, command{Action: action, topic: topicCaret, place: editing})
	}
	for _, action := range application.viewer.EditingActions(application) {
		result = append(result, command{Action: action, topic: topicEditing, place: editing})
	}
	return result
}

// windowCommands are the window's own keys, in the order they are tried. The help lists them.
func (application *Window) windowCommands() []command {
	do := func(work func()) func(*ui.Context) { return func(*ui.Context) { work() } }
	viewerOpen := func() bool { return application.viewer.IsOpen() }
	hasRows := func() bool { return len(application.sidebar.Rows) > 0 }
	return []command{
		{topic: topicWindow, inDialogs: true, Action: shortcut.Action{ID: "quit", Icon: "log-out", Description: "Quit",
			Keys: keys("Command+Q"), Do: do(application.quit)}},
		{topic: topicWindow, inDialogs: true, Action: shortcut.Action{ID: "full-screen", Icon: "maximize", Description: "The whole screen, or a window again",
			Keys: keys("F11"), Do: func(context *ui.Context) { context.SetFullscreen(!context.Fullscreen()) }}},
		{topic: topicFinding, Action: shortcut.Action{ID: "find-text-in-project", Icon: "file-text", Description: "Find a text in the files of the project you are in",
			Keys: keys("Command+F"), Do: do(application.findInProject)}},
		{topic: topicFinding, Action: shortcut.Action{ID: "find-text", Icon: "text-search", Description: "Find a text in the files of every project",
			Keys: keys("Command+Shift+F"), Do: do(func() { application.finder.Show(finder.ContentScope) })}},
		{topic: topicFinding, Action: shortcut.Action{ID: "filter-sidebar", Icon: "list-filter", Description: "Filter the projects and files the sidebar lists (Enter goes to them)",
			Keys: keys("Alt+F"), Do: do(func() {
				application.sidebar.FilterAsked = true
				application.focus = sidebarPane
			})}},
		{topic: topicFinding, Action: shortcut.Action{ID: "find-file", Icon: "file-search", Description: "Find a file by its name, in any project",
			Keys: keys("Shift twice"), Do: do(func() { application.finder.Show(finder.NamesScope) })}},
		{topic: topicProjects, Action: shortcut.Action{ID: "open-folder", Icon: "folder-open", Description: "Open a repository or a folder of repositories",
			Keys: keys("Command+O"), Do: do(application.OpenFolder)}},
		{topic: topicProjects, Action: shortcut.Action{ID: "reload", Icon: "refresh-cw", Description: "Read every project again",
			Keys: keys("Command+R"), Do: do(func() {
				application.reloadAll()
				application.toast = "Reading the projects again"
			})}},
		{topic: topicChanges, Action: shortcut.Action{ID: "choose-base", Icon: "git-compare", Description: "Compare against another branch, tag or commit",
			Keys: keys("Command+Shift+B"), Do: do(application.openBaseDialog)}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "stop-editing", Icon: "pencil-off", Description: "Stop editing: the sidebar takes the keyboard",
			Keys: []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers()}, Do: do(func() { application.focus = sidebarPane })}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "save", Icon: "save", Description: "Save",
			Keys: keys("Command+S"), Do: do(func() { application.save() })}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "undo", Icon: "undo-2", Description: "Undo",
			Keys: keys("Command+Z"), Do: do(func() { application.viewer.Apply(application, func(buffer *text.Buffer) { buffer.Undo() }) })}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "redo", Icon: "redo-2", Description: "Redo",
			Keys: keys("Command+Shift+Z"), Do: do(func() { application.viewer.Apply(application, func(buffer *text.Buffer) { buffer.Redo() }) })}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "cut", Icon: "scissors", Description: "Cut",
			Keys: keys("Command+X"), Do: func(context *ui.Context) { application.clipboardEdit(context, cutting) }}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "copy", Icon: "copy", Description: "Copy",
			Keys: keys("Command+C"), Do: func(context *ui.Context) { application.clipboardEdit(context, copying) }}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "paste", Icon: "clipboard", Description: "Paste",
			Keys: keys("Command+V"), Do: func(context *ui.Context) { application.clipboardEdit(context, pasting) }}},
		{topic: topicEditing, place: editing, Action: shortcut.Action{ID: "select-all", Icon: "text-select", Description: "Select all",
			Keys: keys("Command+A"), Do: do(func() { application.viewer.Apply(application, func(buffer *text.Buffer) { buffer.SelectAll() }) })}},
		{topic: topicProjects, Action: shortcut.Action{ID: "leave-project", Icon: "arrow-left", Description: "Back to every project",
			Keys:    []shortcut.Press{shortcut.Chord("Esc").WithAnyModifiers(), shortcut.Chord("Backspace").WithAnyModifiers()},
			Applies: func() bool { return application.sidebar.Entered != "" },
			Do: do(func() {
				application.sidebar.Leave(application)
				application.focus = sidebarPane
			})}},
		{topic: topicProjects, Action: shortcut.Action{ID: "enter-project", Icon: "log-in", Description: "Enter the project: the sidebar lists only its tree",
			Keys: keys("Command+E"), Do: do(application.enterCurrentProject)}},
		{topic: topicWindow, Action: shortcut.Action{ID: "toggle-sidebar", Icon: "panel-left", Description: "Hide the sidebar, the file taking its room, or show it again",
			Keys: keys("Command+Shift+E"), Do: do(application.toggleSidebar)}},
		{topic: topicWindow, Action: shortcut.Action{ID: "switch-pane", Icon: "arrow-left-right", Description: "Move between the sidebar and the file",
			Keys: []shortcut.Press{shortcut.Chord("Tab").WithAnyModifiers(), shortcut.Chord("Command+Tab")}, Do: do(application.toggleFocus)}},
		// with Shift: macOS's window menu takes ⌘M to minimize
		{topic: topicChanges, Action: shortcut.Action{ID: "next-changed-file", Icon: "file-diff", Description: "Next changed file, across every project",
			Keys: keys("Command+Shift+N"), Do: do(func() { application.stepChangedFile(1) })}},
		{topic: topicChanges, Action: shortcut.Action{ID: "previous-changed-file", Icon: "file-diff", Description: "Previous changed file, across every project",
			Keys: keys("Command+Shift+M"), Do: do(func() { application.stepChangedFile(-1) })}},
		{topic: topicChanges, Action: shortcut.Action{ID: "next-change", Icon: "diff", Description: "Next change in the file",
			Keys: keys("F7"), Do: do(func() { application.viewer.StepHunk(1) })}},
		{topic: topicChanges, Action: shortcut.Action{ID: "previous-change", Icon: "diff", Description: "Previous change in the file",
			Keys: keys("Shift+F7"), Do: do(func() { application.viewer.StepHunk(-1) })}},
		{topic: topicChanges, Action: shortcut.Action{ID: "toggle-diff", Icon: "git-compare-arrows", Description: "Diff or the whole file",
			Keys: keys("Command+D"), Do: do(application.toggleView)}},
		{topic: topicView, Action: shortcut.Action{ID: "toggle-fold", Icon: "fold-vertical", Description: "Fold the unchanged lines, or show them all",
			Keys: keys("Command+U"), Do: do(func() {
				if application.viewer.Mode != viewer.FileView {
					application.viewer.ToggleContext()
				}
			})}},
		{topic: topicView, Action: shortcut.Action{ID: "fold-all", Icon: "chevrons-down-up", Description: "Fold every unchanged line",
			Keys: keys("Command+Shift+Minus"), Do: do(func() { application.foldUnchanged(true) })}},
		{topic: topicView, Action: shortcut.Action{ID: "unfold-all", Icon: "chevrons-up-down", Description: "Show every unchanged line",
			Keys: keys("Command+Shift+Plus"), Do: do(func() { application.foldUnchanged(false) })}},
		{topic: topicChanges, Action: shortcut.Action{ID: "only-changes", Icon: "filter", Description: "Only the changes, projects and files, or everything (sidebar and finder)",
			Keys: keys("Command+Shift+G"), Do: do(func() { application.setOnlyChanged(!application.onlyChanged) })}},
		{topic: topicChanges, Action: shortcut.Action{ID: "working-tree", Icon: "git-commit-horizontal", Description: "Count the changes not committed yet, or only commits",
			Keys: keys("Command+Shift+W"), Do: do(func() { application.keepingEdits(application.toggleWorkingTree) })}},
		{topic: topicCode, Action: shortcut.Action{ID: "find-uses", Icon: "list-tree", Description: "Every use of the name at the caret, or clicked",
			Keys: keys("Alt+F7", "Shift+F12"), Applies: viewerOpen, Do: do(application.usesAsked)}},
		{topic: topicCode, Action: shortcut.Action{ID: "go-to-declaration", Icon: "locate", Description: "Go to the declaration of the name at the caret, or clicked, or ⌘-click it; on the declaration, its uses",
			Keys: keys("Command+B", "F12"), Applies: viewerOpen, Do: do(application.definitionAsked)}},
		{topic: topicCode, Action: shortcut.Action{ID: "back", Icon: "history", Description: "Back, after following a name",
			Keys: keys("Command+[", "Command+Alt+Left"), Do: do(func() { application.stepTrail(-1) })}},
		{topic: topicCode, Action: shortcut.Action{ID: "forward", Icon: "history", Description: "Forward, after going back",
			Keys: keys("Command+]", "Command+Alt+Right"), Do: do(func() { application.stepTrail(1) })}},
		{topic: topicEditing, Action: shortcut.Action{ID: "read-only", Icon: "lock", Description: "Read-only: files are only read, or can be edited",
			Keys: keys("Command+Shift+L"), Do: do(func() { application.setReadOnly(!application.settings.ReadOnly) })}},
		{topic: topicView, Action: shortcut.Action{ID: "zoom-in", Icon: "zoom-in", Description: "Larger code (or ⌘ and the wheel over the code)",
			Keys: keys("Command+Plus"), Do: do(func() { application.viewer.Zoom(1) })}},
		{topic: topicView, Action: shortcut.Action{ID: "zoom-out", Icon: "zoom-out", Description: "Smaller code",
			Keys: keys("Command+Minus"), Do: do(func() { application.viewer.Zoom(-1) })}},
		{topic: topicView, Action: shortcut.Action{ID: "zoom-reset", Icon: "search", Description: "The code at its first size",
			Keys: keys("Command+0"), Do: do(func() { application.viewer.Zoom(0) })}},
		{topic: topicProjects, Action: shortcut.Action{ID: "copy-path", Icon: "clipboard-copy", Description: "Copy the open file's path",
			Keys: keys("Command+Shift+C"), Do: application.copyPath}},
		{topic: topicWindow, Action: shortcut.Action{ID: "show-keys", Icon: "keyboard", Description: "These keys",
			Keys: keys("F1"), Do: do(func() { application.settingsScreen.Toggle(settings.Keys) })}},
		{topic: topicWindow, Action: shortcut.Action{ID: "show-settings", Icon: "settings", Description: "The settings",
			Keys: keys("Command+,"), Do: do(func() { application.settingsScreen.Toggle(settings.Appearance) })}},

		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-next", Icon: "arrow-down", Description: "Select the next row",
			Keys: repeating("Down"), Applies: hasRows, Do: do(func() { application.sidebar.MoveSelection(application, 1) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-previous", Icon: "arrow-up", Description: "Select the row before",
			Keys: repeating("Up"), Applies: hasRows, Do: do(func() { application.sidebar.MoveSelection(application, -1) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-page-down", Icon: "chevrons-down", Description: "Select a page of rows down",
			Keys: repeating("PageDown"), Applies: hasRows, Do: do(func() { application.sidebar.MoveSelection(application, application.sidebar.PageRows()) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-page-up", Icon: "chevrons-up", Description: "Select a page of rows up",
			Keys: repeating("PageUp"), Applies: hasRows, Do: do(func() { application.sidebar.MoveSelection(application, -application.sidebar.PageRows()) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-first", Icon: "arrow-up-to-line", Description: "Select the first row",
			Keys: keys("Home"), Applies: hasRows, Do: do(func() { application.sidebar.SelectRow(application, 0) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-last", Icon: "arrow-down-to-line", Description: "Select the last row",
			Keys: keys("End"), Applies: hasRows, Do: do(func() { application.sidebar.SelectRow(application, len(application.sidebar.Rows)-1) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-expand", Icon: "folder-open", Description: "Open a folder, or go into it",
			Keys: repeating("Right"), Applies: hasRows, Do: do(func() { application.sidebar.ExpandSelected(application) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-collapse", Icon: "folder", Description: "Close a folder, or go to its parent",
			Keys: repeating("Left"), Applies: hasRows, Do: do(func() { application.sidebar.CollapseSelected(application) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-open", Icon: "corner-down-left", Description: "Open the row and move to it: a file, a folder, or enter a project",
			Keys: keys("Enter"), Applies: hasRows, Do: do(func() { application.sidebar.OpenSelected(application, true) })}},
		{topic: topicProjects, place: inSidebar, Action: shortcut.Action{ID: "sidebar-show", Icon: "eye", Description: "Show the row, the keyboard staying in the sidebar",
			Keys: keys("Space"), Applies: hasRows, Do: do(func() { application.sidebar.OpenSelected(application, false) })}},

		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-down", Icon: "arrow-down", Description: "Scroll a line down",
			Keys: repeating("Down"), Do: do(func() { application.viewer.ScrollLines(1) })}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-up", Icon: "arrow-up", Description: "Scroll a line up",
			Keys: repeating("Up"), Do: do(func() { application.viewer.ScrollLines(-1) })}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-page-up", Icon: "chevrons-up", Description: "Scroll a page up",
			Keys: repeating("Shift+Space", "PageUp"), Do: do(func() { application.viewer.ScrollPages(-1) })}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-page-down", Icon: "chevrons-down", Description: "Scroll a page down",
			Keys: repeating("Space", "PageDown"), Do: do(func() { application.viewer.ScrollPages(1) })}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-to-top", Icon: "arrow-up-to-line", Description: "Go to the top",
			Keys: keys("Home"), Do: do(application.viewer.ScrollToStart)}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-to-bottom", Icon: "arrow-down-to-line", Description: "Go to the bottom",
			Keys: keys("End"), Do: do(application.viewer.ScrollToEnd)}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-right", Icon: "arrow-right", Description: "Scroll right",
			Keys: repeating("Right"), Do: do(func() { application.viewer.ScrollSideways(1) })}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "scroll-left", Icon: "arrow-left", Description: "Scroll left",
			Keys: repeating("Left"), Do: do(func() { application.viewer.ScrollSideways(-1) })}},
		{topic: topicView, place: inViewer, Action: shortcut.Action{ID: "open-fold", Icon: "unfold-vertical", Description: "Open a fold in sight",
			Keys: keys("Enter"), Do: do(application.viewer.OpenFoldInSight)}},
	}
}

// foldUnchanged folds every unchanged line of the diff, or shows them all.
func (application *Window) foldUnchanged(fold bool) {
	if application.viewer.Mode != viewer.FileView && application.viewer.Unfolded() == fold {
		application.viewer.ToggleContext()
	}
}
