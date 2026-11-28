package versioncontrol

import (
	"bytes"
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Hit is a line of a file that holds the text searched for.
type Hit struct {
	Path   string
	Line   int    // from 1
	Column int    // where the first match starts in the line, in bytes from 0
	Text   string // the line
}

// SearchOptions say how a project's files are searched.
type SearchOptions struct {
	// WorkingTree searches the files on disk, the new ones git does not know yet included;
	// otherwise the last commit is searched.
	WorkingTree bool
	// PerFile keeps at most this many lines of each file; 0 keeps them all.
	PerFile int
	// Word matches the text as a whole word only; Files, when set, are the only files searched,
	// as git pathspecs ("*.java").
	Word  bool
	Files []string
}

// largestSearched is the largest file read when Coddy searches without a version control's help:
// larger ones are data, not code a person reads.
const largestSearched = 1 << 20 // bytes

// binarySniff is how much of a file's start is looked at for a NUL byte, as git does, to tell a
// binary file from text.
const binarySniff = 8000 // bytes

// Search finds the lines of a project's text files that hold a text, as written: ignoring case
// unless the text has a capital letter in it. A version control that is a Searcher searches
// itself; for any other, the files it lists are read one by one, skipping binary files and those
// over a megabyte. It only reads, and stops when stop is cancelled. Finding nothing gives no hits
// and no error.
func Search(stop context.Context, control VersionControl, folder, text string, options SearchOptions) ([]Hit, error) {
	if searcher, found := control.(Searcher); found {
		return searcher.Search(stop, folder, text, options)
	}
	files, err := control.Files(stop, folder)
	if err != nil {
		return nil, err
	}
	matcher := newLineMatcher(text, options.Word)
	var hits []Hit
	for _, path := range files {
		if err := stop.Err(); err != nil {
			return nil, err
		}
		if !matchesAny(path, options.Files) {
			continue
		}
		content, err := readSearched(control, folder, path, options.WorkingTree)
		if err != nil {
			continue // a file gone or unreadable since it was listed holds nothing to find
		}
		hits = append(hits, matcher.hitsIn(path, content, options.PerFile)...)
	}
	return hits, nil
}

// readSearched reads a file to search: from disk, or at the last commit; nothing for a file too
// large or binary.
func readSearched(control VersionControl, folder, path string, workingTree bool) ([]byte, error) {
	if workingTree {
		if information, err := os.Stat(filepath.Join(folder, filepath.FromSlash(path))); err != nil || information.Size() > largestSearched {
			return nil, err
		}
	}
	var content []byte
	var err error
	if workingTree {
		content, err = ReadOnDisk(folder, path)
	} else {
		content, err = control.ReadAt(folder, LastCommit, path)
	}
	if err != nil || len(content) > largestSearched || bytes.IndexByte(content[:min(len(content), binarySniff)], 0) >= 0 {
		return nil, err
	}
	return content, nil
}

// matchesAny tells whether a file is among the files asked for: every file when none are, and
// otherwise one whose name, or whole path when the pattern has a slash, matches a pattern.
func matchesAny(file string, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, pattern := range patterns {
		subject := file
		if !strings.Contains(pattern, "/") {
			subject = path.Base(file)
		}
		if matched, _ := path.Match(pattern, subject); matched {
			return true
		}
	}
	return false
}

// lineMatcher finds a text in lines, minding case or not, as a word or anywhere.
type lineMatcher struct {
	text       string
	ignoreCase bool
	word       bool
}

func newLineMatcher(text string, word bool) lineMatcher {
	ignoreCase := !HasCapital(text)
	if ignoreCase {
		text = strings.ToLower(text)
	}
	return lineMatcher{text: text, ignoreCase: ignoreCase, word: word}
}

// hitsIn lists the lines of a file that hold the text, at most perFile of them when it is not 0.
func (matcher lineMatcher) hitsIn(path string, content []byte, perFile int) []Hit {
	var hits []Hit
	for index, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if column := matcher.find(line); column >= 0 {
			hits = append(hits, Hit{Path: path, Line: index + 1, Column: column, Text: line})
			if perFile > 0 && len(hits) == perFile {
				break
			}
		}
	}
	return hits
}

// find is where the text first starts in a line, in bytes from 0, or -1.
func (matcher lineMatcher) find(line string) int {
	searched := line
	if matcher.ignoreCase {
		searched = strings.ToLower(line) // only ASCII changes length, so the columns hold for code
	}
	for start := 0; start <= len(searched); {
		found := strings.Index(searched[start:], matcher.text)
		if found < 0 {
			return -1
		}
		at := start + found
		if !matcher.word || isWordAt(searched, at, len(matcher.text)) {
			return at
		}
		start = at + 1
	}
	return -1
}

// isWordAt tells whether the text at a place of a line stands as a word: no letter, digit or
// underscore just before or just after it.
func isWordAt(line string, at, length int) bool {
	before, _ := utf8.DecodeLastRuneInString(line[:at])
	after, _ := utf8.DecodeRuneInString(line[at+length:])
	return !isWordLetter(before) && !isWordLetter(after)
}

func isWordLetter(letter rune) bool {
	return letter == '_' || unicode.IsLetter(letter) || unicode.IsDigit(letter)
}

// HasCapital tells whether a text has a capital letter in it, which makes a search mind case.
func HasCapital(text string) bool {
	for _, letter := range text {
		if unicode.IsUpper(letter) {
			return true
		}
	}
	return false
}
