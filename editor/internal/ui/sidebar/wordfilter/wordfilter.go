// Package wordfilter finds texts by the words typed: a text is found when it holds each word, in
// any order and any case, as a sidebar filters its paths.
package wordfilter

import "strings"

// Matches tells whether a text holds each word of a filter, whatever their case; an empty filter matches all.
func Matches(filter, text string) bool {
	text = strings.ToLower(text)
	for _, word := range strings.Fields(strings.ToLower(filter)) {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// Found are the texts a filter matches, in their order.
func Found(filter string, texts []string) []string {
	var found []string
	for _, text := range texts {
		if Matches(filter, text) {
			found = append(found, text)
		}
	}
	return found
}
