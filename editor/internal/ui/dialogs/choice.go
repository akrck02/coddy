package dialogs

import ui "github.com/akrck02/go-ui"

// Choice lists rows under a title, each with the same icon, to choose one.
type Choice struct {
	Open  bool
	Title string
	Icon  string
	Rows  []string
}

// Build shows the list while it is open; it tells which row was chosen in the frame it is chosen.
func (choice *Choice) Build(context *ui.Context) (row int, chosen bool) {
	if !choice.Open {
		return 0, false
	}
	row = -1
	if context.Sheet(choice.Title, ui.SheetOptions{}, func() {
		for index, words := range choice.Rows {
			if context.Selectable(choice.Icon, words, false) {
				row = index
			}
		}
	}) {
		choice.Open = false
	}
	if row < 0 {
		return 0, false
	}
	choice.Open = false
	return row, true
}
