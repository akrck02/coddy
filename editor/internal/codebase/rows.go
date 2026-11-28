package codebase

import "github.com/akrck02/coddy/editor/internal/versioncontrol"

// Row is a row of a diff as shown: a line of code, or a fold standing for unchanged lines hidden
// between two changes.
type Row struct {
	Line versioncontrol.DiffLine
	// Folded, when above 0, makes this row a fold of that many unchanged lines, starting at
	// FoldStart in the diff.
	Folded    int
	FoldStart int
}

// IsFold tells whether the row stands for hidden lines.
func (row Row) IsFold() bool { return row.Folded > 0 }

// DiffRows shows a diff with the unchanged lines more than context lines away from a change folded
// away, except the folds opened (by where they start in the diff). A negative context shows all.
func DiffRows(diff []versioncontrol.DiffLine, context int, opened map[int]bool) []Row {
	rows := make([]Row, 0, len(diff))
	if context < 0 {
		for _, line := range diff {
			rows = append(rows, Row{Line: line})
		}
		return rows
	}
	return foldRows(diff, nearChanges(diff, context), opened)
}

// foldRows folds away the lines of a diff not near, except the folds opened.
func foldRows(diff []versioncontrol.DiffLine, near []bool, opened map[int]bool) []Row {
	rows := make([]Row, 0, len(diff))
	for index := 0; index < len(diff); {
		if near[index] {
			rows = append(rows, Row{Line: diff[index]})
			index++
			continue
		}
		start := index
		for index < len(diff) && !near[index] {
			index++
		}
		if opened[start] {
			for _, line := range diff[start:index] {
				rows = append(rows, Row{Line: line})
			}
			continue
		}
		rows = append(rows, Row{Folded: index - start, FoldStart: start})
	}
	return rows
}

// nearChanges marks the lines that are changes or within context lines of one.
func nearChanges(diff []versioncontrol.DiffLine, context int) []bool {
	near := make([]bool, len(diff))
	lastChange := -1 << 30
	for index, line := range diff {
		if line.Kind != versioncontrol.Context {
			lastChange = index
		}
		if index-lastChange <= context {
			near[index] = true
		}
	}
	lastChange = 1 << 30
	for index := len(diff) - 1; index >= 0; index-- {
		if diff[index].Kind != versioncontrol.Context {
			lastChange = index
		}
		if lastChange-index <= context {
			near[index] = true
		}
	}
	return near
}

// FocusRows shows a file of count lines, each unchanged, with the lines more than context lines
// away from a line in focus (by number, from 1) folded away, except the folds opened (by where they
// start, a line from 0). A negative context shows all. It gives the file as an unchanged diff too,
// which the folds count in.
func FocusRows(count int, focus map[int]bool, context int, opened map[int]bool) ([]Row, []versioncontrol.DiffLine) {
	diff := make([]versioncontrol.DiffLine, count)
	near := make([]bool, count)
	for index := range diff {
		diff[index] = versioncontrol.DiffLine{Kind: versioncontrol.Context, OldNumber: index + 1, NewNumber: index + 1}
		near[index] = context < 0
	}
	for number := range focus {
		for index := max(number-1-context, 0); index <= min(number-1+context, count-1) && context >= 0; index++ {
			near[index] = true
		}
	}
	return foldRows(diff, near, opened), diff
}

// FocusStarts are the rows where a run of lines in focus starts, to jump from one to the next.
func FocusStarts(rows []Row, focus map[int]bool) []int {
	var starts []int
	previous := false
	for index, row := range rows {
		inFocus := !row.IsFold() && focus[row.Line.NewNumber]
		if inFocus && !previous {
			starts = append(starts, index)
		}
		previous = inFocus
	}
	return starts
}

// HunkStarts are the rows where a run of changes starts, to jump from one to the next.
func HunkStarts(rows []Row) []int {
	var starts []int
	previousChanged := false
	for index, row := range rows {
		changed := !row.IsFold() && row.Line.Kind != versioncontrol.Context
		if changed && !previousChanged {
			starts = append(starts, index)
		}
		previousChanged = changed
	}
	return starts
}

// Counts tells how many lines a diff adds and removes.
func Counts(diff []versioncontrol.DiffLine) (added, removed int) {
	for _, line := range diff {
		switch line.Kind {
		case versioncontrol.Insertion:
			added++
		case versioncontrol.Removal:
			removed++
		}
	}
	return added, removed
}
