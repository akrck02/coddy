package settings

import (
	"strconv"
	"strings"

	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	ui "github.com/akrck02/go-ui"
)

const (
	// keysListWidth is the widest the list of keys grows, so an action and its keys stay close
	keysListWidth = 860
	// keyCapsWidth is the room of an action's keys, on the right of its row
	keyCapsWidth = 300
	// alternativeKeysGap is the room between two keys that do the same, three times a cap's gap
	alternativeKeysGap = 12
	// keyIconSize is the size of an action's icon, and of a section's, in pixels
	keyIconSize = 16
	// profileSheetWidth is the width of the sheet that names a profile, in pixels
	profileSheetWidth = 420
)

// KeySection is the actions of one topic: its title and icon, and a row for each action.
type KeySection struct {
	Title, Icon string
	Rows        []KeyRow
}

// KeyRow is an action as the keys screen shows it.
type KeyRow struct {
	// ID names the action to change its keys; "" for a key the editor answers itself, which stays
	ID          string
	Icon        string
	Description string
	// Where says where it works, when not anywhere: "In the sidebar", "In the Uses mode"
	Where string
	// Keys are how each of its keys is written, "⌘⇧F"; Changed tells the profile changed them
	Keys    []string
	Changed bool
}

// keysEditor is what the keys screen keeps between frames.
type keysEditor struct {
	search string
	// topic is the section shown, a place in the window's KeySections
	topic int
	// recording is the action whose key is being changed, "" while none is, and slot which of its keys
	recording string
	slot      int
	// pending is a chord pressed that runs another action already, described by conflict
	pending  shortcut.Press
	conflict string
	// problem is why the last chord pressed, or the last change, was refused
	problem string
	// naming is what the sheet does, name what is typed in it and nameProblem why it was refused
	naming      naming
	name        string
	nameProblem string
}

// buildKeys is the keys section: the profile chosen, a search field, the topics and their actions;
// in a profile of the person's, a click on a key changes it.
func (screen *Screen) buildKeys(context *ui.Context, window Window) {
	editor := &screen.keys
	editable := window.KeyProfile() != shortcut.BuiltIn
	if editor.recording != "" && editor.conflict == "" {
		editor.record(window)
	}
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Fixed(keysListWidth), Gap: 24}, func() {
		editor.buildProfiles(context, window, editable)
		context.Frame(ui.Layout{Width: ui.Grow(), Padding: ui.PadXY(12, 2), Gap: 8, AlignY: ui.Center},
			ui.Look{Fill: context.Theme.Sunken, Radius: 8}, func() {
				context.IconSized("search", keyIconSize, context.Theme.InkQuiet)
				context.EntryField("Search the keys", &editor.search,
					ui.TextFieldOptions{Placeholder: "Search an action or a key", Plain: true})
			})
		editor.buildTopics(context, window, editable)
	})
}

// buildTopics is a chip for each topic and the actions of the one chosen; while a search finds
// nothing in it, the first topic that has some is shown.
func (editor *keysEditor) buildTopics(context *ui.Context, window Window, editable bool) {
	sections := window.KeySections()
	found := make([][]KeyRow, len(sections))
	for index, section := range sections {
		found[index] = matching(section, editor.search)
	}
	if editor.topic >= len(sections) || len(found[editor.topic]) == 0 {
		for index := range found {
			if len(found[index]) > 0 {
				editor.topic = index
				break
			}
		}
	}
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 8, Wrap: true}, func() {
		context.Push("topics")
		defer context.Pop()
		for index, section := range sections {
			count := strconv.Itoa(len(found[index]))
			if buildTabChip(context, window.Look(), section.Icon, section.Title, count, index == editor.topic) {
				editor.topic = index
			}
		}
	})
	if editor.topic >= len(sections) || len(found[editor.topic]) == 0 {
		context.Text("No action or key matches “"+editor.search+"”", ui.TextStyle{Color: context.Theme.InkSoft})
		return
	}
	editor.buildSection(context, window, sections[editor.topic], found[editor.topic], editable)
}

// matching are a section's rows whose action, place or keys hold the words searched for, all of
// them when the section's title does, or nothing is searched.
func matching(section KeySection, search string) []KeyRow {
	search = strings.ToLower(strings.TrimSpace(search))
	if search == "" || strings.Contains(strings.ToLower(section.Title), search) {
		return section.Rows
	}
	var rows []KeyRow
	for _, row := range section.Rows {
		words := strings.ToLower(row.Description + " " + row.Where + " " + strings.Join(row.Keys, " "))
		if strings.Contains(words, search) {
			rows = append(rows, row)
		}
	}
	return rows
}

// buildSection is the actions of a topic: a card with a row for each, a hairline between rows.
func (editor *keysEditor) buildSection(context *ui.Context, window Window, section KeySection, rows []KeyRow, editable bool) {
	palette := context.Theme
	card := ui.Look{Fill: palette.Sunken, Radius: 10}
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.PadXY(16, 4)}, card, func() {
		context.Push(section.Title)
		defer context.Pop()
		for index, row := range rows {
			if index > 0 {
				context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: palette.Line}, nil)
			}
			editor.buildRow(context, window, row, editable && row.ID != "")
		}
	})
}

// buildRow is an action: its icon, what it does and where, and its keys on the right.
func (editor *keysEditor) buildRow(context *ui.Context, window Window, row KeyRow, editable bool) {
	palette := context.Theme
	context.Push(row.ID + row.Description)
	defer context.Pop()
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.PadXY(0, 10), Gap: 8}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 12, AlignY: ui.Center}, func() {
			context.IconSized(row.Icon, keyIconSize, palette.InkSoft)
			context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 2}, func() {
				// go-ui draws a text on one line, so the words wrap as pieces of a box
				context.Box(ui.Layout{Width: ui.Grow(), Gap: 4, Wrap: true}, func() {
					for _, word := range strings.Fields(row.Description) {
						context.Label(word)
					}
				})
				if row.Where != "" {
					context.Text(row.Where, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet})
				}
			})
			editor.buildCaps(context, window, row, editable)
		})
		if editor.recording == row.ID && row.ID != "" {
			editor.buildWaiting(context, window)
		}
	})
}

// buildCaps is an action's keys as caps; in a profile of the person's each is a button that
// records new keys, and a changed action has one that gives Coddy's back.
func (editor *keysEditor) buildCaps(context *ui.Context, window Window, row KeyRow, editable bool) {
	palette := context.Theme
	// a wide gap, not a dot, between keys, so none is left alone where the line wraps
	context.Box(ui.Layout{Width: ui.Fixed(keyCapsWidth), Gap: alternativeKeysGap, Wrap: true, AlignX: ui.End, AlignY: ui.Center}, func() {
		if len(row.Keys) == 0 {
			context.Text("No key", ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet})
		}
		for index, key := range row.Keys {
			if !editable {
				controls.KeyCaps(context, key)
				continue
			}
			editor.buildCapButton(context, row.ID, index, key)
		}
		if editable && row.Changed && context.ToolButton("rotate-ccw", "", "Give it Coddy's keys again", false) {
			editor.stopRecording()
			editor.problem = problemWords(window.ResetKeys(row.ID))
		}
	})
}

// buildCapButton is one key of an action as a button that records its new keys.
func (editor *keysEditor) buildCapButton(context *ui.Context, id string, slot int, key string) {
	palette := context.Theme
	recording := editor.recording == id && editor.slot == slot
	normal := ui.Look{Radius: 6}
	if recording {
		normal = ui.Look{Radius: 6, Fill: palette.PrimaryTint, Border: palette.Primary, BorderWidth: 1}
	}
	// as tall as a cap, so the row keeps its height while it records
	layout := ui.Layout{Height: ui.Fixed(controls.KeyCapHeight), AlignY: ui.Center}
	if recording {
		layout.Padding = ui.PadXY(10, 0)
	}
	hovered := normal
	hovered.Border, hovered.BorderWidth = palette.Primary, 1
	looks := ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}
	name := "Change " + key
	clicked := context.Clickable(name, layout, looks, func() {
		if recording {
			context.Text("Press the keys…", ui.TextStyle{Size: palette.SmallTextSize, Color: palette.Primary})
			return
		}
		controls.KeyCaps(context, key)
	})
	context.Describe(ui.Description{Role: ui.ButtonRole, Label: name})
	context.Tooltip("Click, then press the new keys")
	if clicked {
		editor.stopRecording()
		editor.recording, editor.slot = id, slot
	}
}

// modifiers are the keys that keep a letter from typing, as this system names them.
func modifiers() string { return controls.ModifierName("⌘") + " or " + controls.ModifierName("⌥") }
