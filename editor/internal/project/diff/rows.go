// Package diff is a file's diff as it is shown: its rows, with unchanged lines far from a change
// folded, where its runs of changes start, the gutter's marks and the changed middle of a line.
package diff

import "github.com/akrck02/coddy/editor/internal/versioncontrol"

// Row is a row of a diff as shown: a line of code, or a fold of hidden unchanged lines.
type Row struct {
	Line versioncontrol.DiffLine
	// Folded, when above 0, makes this row a fold of that many lines from FoldStart.
	Folded    int
	FoldStart int
}

// IsFold tells whether the row stands for hidden lines.
func (row Row) IsFold() bool { return row.Folded > 0 }

// Rows folds unchanged lines further than context from a change, but the folds opened (by
// their start in the diff). A negative context shows all.
func Rows(diff []versioncontrol.DiffLine, context int, opened map[int]bool) []Row {
	return foldRows(diff, nearChanges(diff, context), opened)
}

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

// nearChanges tells which lines are within context of a change; every one for a negative context.
func nearChanges(diff []versioncontrol.DiffLine, context int) []bool {
	near := make([]bool, len(diff))
	if context < 0 {
		for index := range near {
			near[index] = true
		}
		return near
	}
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

// FocusRows is Rows for an unchanged file of count lines, folding around the lines in focus
// (from 1); it also gives the diff the folds count in.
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
	return runStarts(rows, func(line versioncontrol.DiffLine) bool { return focus[line.NewNumber] })
}

// HunkStarts are the rows where a run of changes starts, to jump from one to the next.
func HunkStarts(rows []Row) []int {
	return runStarts(rows, func(line versioncontrol.DiffLine) bool { return line.Kind != versioncontrol.Context })
}

// runStarts are the rows where a run of lines that are in it starts; a fold ends a run.
func runStarts(rows []Row, in func(versioncontrol.DiffLine) bool) []int {
	var starts []int
	previous := false
	for index, row := range rows {
		inRun := !row.IsFold() && in(row.Line)
		if inRun && !previous {
			starts = append(starts, index)
		}
		previous = inRun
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
