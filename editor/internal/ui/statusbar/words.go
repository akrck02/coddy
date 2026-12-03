package statusbar

import (
	"fmt"

	"github.com/akrck02/coddy/editor/internal/format/english"
)

// The bar's words, each made only when what it says changes.
func readingWords(count int) string      { return fmt.Sprintf("reading %d…", count) }
func changedFilesWords(count int) string { return english.Count(count, "file") + " changed" }
func fraction(parts [2]int) string       { return fmt.Sprintf("%d/%d", parts[0], parts[1]) }
func branchWords(branch Branch) string   { return branch.Name + " ← " + branch.Base }

func projectsWords(parts [2]int) string {
	return fmt.Sprintf("%d of %d projects have changes", parts[0], parts[1])
}

func aheadWords(branch Branch) string {
	return fmt.Sprintf("%s is %s ahead of %s", branch.Name, english.Count(branch.Ahead, "commit"), branch.Base)
}
