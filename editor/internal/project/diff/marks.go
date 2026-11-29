package diff

import "github.com/akrck02/coddy/editor/internal/versioncontrol"

// Mark is how a line of the file is marked in the gutter, as Zed marks it.
type Mark int

const (
	NoMark       Mark = iota
	AddedMark         // a new line
	ModifiedMark      // a line that replaced others
	RemovedAbove      // lines were removed just above this one
	RemovedBelow      // lines were removed below the last line
)

// LineMarks marks the lines of the file as it is now, by number from 1, from its diff.
func LineMarks(diff []versioncontrol.DiffLine) map[int]Mark {
	marks := map[int]Mark{}
	lastNew := 0
	for index := 0; index < len(diff); {
		if diff[index].Kind == versioncontrol.Context {
			lastNew = diff[index].NewNumber
			index++
			continue
		}
		removed := 0
		for ; index < len(diff) && diff[index].Kind == versioncontrol.Removal; index++ {
			removed++
		}
		var added []int
		for ; index < len(diff) && diff[index].Kind == versioncontrol.Insertion; index++ {
			added = append(added, diff[index].NewNumber)
		}
		for _, number := range added {
			marks[number] = AddedMark
			if removed > 0 {
				marks[number] = ModifiedMark
			}
		}
		if len(added) > 0 {
			lastNew = added[len(added)-1]
			continue
		}
		// only removals: mark the line after them, or the last line at the end of the file
		if index < len(diff) {
			if marks[diff[index].NewNumber] == NoMark {
				marks[diff[index].NewNumber] = RemovedAbove
			}
		} else if lastNew > 0 && marks[lastNew] == NoMark {
			marks[lastNew] = RemovedBelow
		}
	}
	return marks
}
