package navigation

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// isNamePart tells whether a character may be part of a name: letters, digits and _.
func isNamePart(character rune) bool {
	return character == '_' || unicode.IsLetter(character) || unicode.IsDigit(character)
}

// WordAt is the name a character of a line is in: letters, digits and _.
func WordAt(line string, column int) string {
	characters := []rune(line)
	start, end := min(max(column, 0), len(characters)), min(max(column, 0), len(characters))
	for start > 0 && isNamePart(characters[start-1]) {
		start--
	}
	for end < len(characters) && isNamePart(characters[end]) {
		end++
	}
	return string(characters[start:end])
}

// wordColumns are where a name stands as a whole word in a line, in bytes: git grep gives the first only.
func wordColumns(line, name string) []int {
	var columns []int
	for from := 0; from <= len(line)-len(name); {
		at := strings.Index(line[from:], name)
		if at < 0 {
			break
		}
		at += from
		before := at > 0 && isNameBefore(line, at)
		after := at+len(name) < len(line) && isNameAt(line, at+len(name))
		if !before && !after {
			columns = append(columns, at)
		}
		from = at + len(name)
	}
	return columns
}

// isNameAt tells whether the character at a byte of a line is part of a name.
func isNameAt(line string, at int) bool {
	character, _ := utf8.DecodeRuneInString(line[at:])
	return isNamePart(character)
}

// isNameBefore tells whether the character before a byte of a line is part of a name.
func isNameBefore(line string, at int) bool {
	character, _ := utf8.DecodeLastRuneInString(line[:at])
	return isNamePart(character)
}
