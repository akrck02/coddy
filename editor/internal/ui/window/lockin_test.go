package window

import (
	"fmt"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"testing"

	"github.com/akrck02/go-renderer/input"
	"github.com/akrck02/go-ui/uitest"
)

// The keys the help lists that the other shortcut tables leave out: the file's and the sidebar's
// pages, leaving a project with Esc, and unfolding every line of a diff.
func TestTheRestOfTheShortcutsDoTheirJob(test *testing.T) {
	long := func(name string, prepare func(*testing.T, *Window, *uitest.Window), keys func(*uitest.Window), holds func(*Window) string) binding {
		return binding{name: name, open: "tides/coast.txt", long: true, prepare: prepare, press: keys, holds: holds}
	}
	runShortcuts(test, []binding{
		long("PageDown scrolls down a page", focusEditor, pressing(input.KeyPageDown), func(application *Window) string {
			return unless(offset(application) > 10*application.viewer.List.RowHeight, "the file did not scroll a page")
		}),
		long("PageUp scrolls up a page", scrollDownFirst, pressing(input.KeyPageUp), scrolledUp),
		{name: "PageDown selects a page of rows further, or the last", long: true, prepare: selectTopRow, press: pressing(input.KeyPageDown),
			holds: func(application *Window) string {
				want := min(application.sidebar.PageRows(), len(application.sidebar.Rows)-1)
				return unless(want > 0 && application.sidebar.Selected == want,
					fmt.Sprintf("the selection moved to row %d of %d, want %d", application.sidebar.Selected, len(application.sidebar.Rows), want))
			}},
		{name: "PageUp selects a page of rows back, or the first", long: true,
			prepare: func(test *testing.T, application *Window, window *uitest.Window) {
				selectTopRow(test, application, window)
				press(window, input.KeyEnd)
			},
			press: pressing(input.KeyPageUp),
			holds: func(application *Window) string {
				return unless(application.sidebar.Selected == 0, fmt.Sprintf("the selection moved to row %d", application.sidebar.Selected))
			}},
		{name: "Esc leaves the project entered", open: "lighthouse/src/lamp.go",
			prepare: func(test *testing.T, application *Window, window *uitest.Window) {
				focusEditor(test, application, window)
				pressing(input.KeyE, input.KeySuper)(window)
			},
			press: pressing(input.KeyEscape),
			holds: func(application *Window) string {
				return unless(application.sidebar.Entered == "", "the project is still entered")
			}},
		unfoldingEveryLine(),
	})
}

// unfoldingEveryLine folds every unchanged line of a diff, then shows them all again.
func unfoldingEveryLine() binding {
	var rowsWhole int
	return binding{name: "⌘⇧+ shows every unchanged line of a diff again", open: "tides/coast.txt", long: true, review: true,
		prepare: func(test *testing.T, application *Window, window *uitest.Window) {
			focusEditor(test, application, window)
			rowsWhole = application.viewer.RowCount()
			press(window, input.KeyMinus, input.KeySuper, input.KeyShift)
			if application.viewer.RowCount() >= rowsWhole {
				test.Fatalf("⌘⇧- left %d rows of %d", application.viewer.RowCount(), rowsWhole)
			}
		},
		press: pressing(input.KeyPlus, input.KeySuper, input.KeyShift),
		holds: func(application *Window) string {
			return unless(application.viewer.RowCount() == rowsWhole, fmt.Sprintf("the diff shows %d rows, want %d", application.viewer.RowCount(), rowsWhole))
		}}
}

// Zooming keeps the reader's place: the line at the top of the code stays at the top.
func TestZoomingKeepsTheLineAtTheTopOfTheCode(test *testing.T) {
	folder := makeRepository(test)
	addLongRepository(test, folder)
	application := newReader(Settings{Folders: []string{folder}, Synchronous: true, Open: "tides/coast.txt", ReadOnly: true})
	window := newWindow(test, application)
	application.keyboard.Focus = pane.ViewerFocus
	for range 20 {
		press(window, input.KeyDown)
	}
	topLine := func() int {
		list := &application.viewer.List
		return int((list.Offset + list.RowHeight/2) / list.RowHeight)
	}
	before := topLine()
	if before == 0 {
		test.Fatal("Down did not scroll the file")
	}
	for _, step := range []struct {
		name string
		key  input.Key
	}{{"⌘+", input.KeyPlus}, {"⌘+", input.KeyPlus}, {"⌘-", input.KeyMinus}, {"⌘0", input.Key0}} {
		press(window, step.key, input.KeySuper)
		if line := topLine(); line != before {
			test.Errorf("after %s the line at the top is %d, want %d", step.name, line, before)
		}
	}
}
