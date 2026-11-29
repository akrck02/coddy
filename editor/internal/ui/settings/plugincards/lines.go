package plugincards

import "strings"

// splitInTwoLines breaks a text between words into two lines that fit a width, the second ending
// in an ellipsis when it is longer still; a first word too wide is left whole.
func splitInTwoLines(text string, width float32, measure func(string) float32) (first, second string) {
	words := strings.Fields(text)
	taken := 1
	for taken < len(words) && measure(strings.Join(words[:taken+1], " ")) <= width {
		taken++
	}
	first = strings.Join(words[:min(taken, len(words))], " ")
	if taken >= len(words) {
		return first, ""
	}
	second = strings.Join(words[taken:], " ")
	if measure(second) <= width {
		return first, second
	}
	rest := words[taken:]
	for count := len(rest) - 1; count > 0; count-- {
		shortened := strings.TrimRight(strings.Join(rest[:count], " "), ",;:.") + "…"
		if measure(shortened) <= width {
			return first, shortened
		}
	}
	return first, "…"
}
