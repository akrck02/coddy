package versioncontrol

import (
	"bufio"
	"bytes"
	"strconv"
	"strings"

	"github.com/akrck02/go-renderer/failure"
)

// LineKind is what a line of a diff is.
type LineKind int

const (
	Context LineKind = iota // the same on both sides
	Insertion
	Removal
)

// DiffLine is one line of a file's diff, with its number on each side (0 where it is not there).
type DiffLine struct {
	Kind      LineKind
	OldNumber int
	NewNumber int
}

// FileDiff is every line of both sides of a file, in order.
type FileDiff struct {
	Lines  []DiffLine
	Binary bool
}

type hunkReader struct {
	diff                 FileDiff
	inHunk               bool
	oldNumber, newNumber int
}

// ParseUnifiedDiff reads a unified diff of one file, as git writes it, into numbered lines.
func ParseUnifiedDiff(output []byte) (FileDiff, error) {
	var reader hunkReader
	scanner := bufio.NewScanner(bytes.NewReader(output))
	scanner.Buffer(make([]byte, 0, 64*1024), 64*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !reader.inHunk && (strings.HasPrefix(line, "Binary files ") || strings.HasPrefix(line, "GIT binary patch")) {
			reader.diff.Binary = true
			return reader.diff, nil
		}
		if err := reader.read(line); err != nil {
			return reader.diff, err
		}
	}
	return reader.diff, scanner.Err()
}

// read numbers one line of the diff; a hunk's header starts counting again.
func (reader *hunkReader) read(line string) error {
	if strings.HasPrefix(line, "@@") {
		oldStart, newStart, err := parseHunkHeader(line)
		if err != nil {
			return err
		}
		reader.oldNumber, reader.newNumber = oldStart, newStart
		reader.inHunk = true
		return nil
	}
	if !reader.inHunk || line == "" {
		return nil
	}
	switch line[0] {
	case ' ':
		reader.diff.Lines = append(reader.diff.Lines, DiffLine{Kind: Context, OldNumber: reader.oldNumber, NewNumber: reader.newNumber})
		reader.oldNumber++
		reader.newNumber++
	case '+':
		reader.diff.Lines = append(reader.diff.Lines, DiffLine{Kind: Insertion, NewNumber: reader.newNumber})
		reader.newNumber++
	case '-':
		reader.diff.Lines = append(reader.diff.Lines, DiffLine{Kind: Removal, OldNumber: reader.oldNumber})
		reader.oldNumber++
	}
	return nil
}

// parseHunkHeader reads where a hunk starts on each side from "@@ -12,7 +12,9 @@".
func parseHunkHeader(header string) (oldStart, newStart int, err error) {
	fields := strings.Fields(header)
	if len(fields) < 3 {
		return 0, 0, failure.Wrap(UnreadableDiff, "hunk header "+strconv.Quote(header), nil)
	}
	oldStart, err = hunkStart(fields[1], "-")
	if err != nil {
		return 0, 0, err
	}
	newStart, err = hunkStart(fields[2], "+")
	return oldStart, newStart, err
}

func hunkStart(field, sign string) (int, error) {
	field = strings.TrimPrefix(field, sign)
	if comma := strings.IndexByte(field, ','); comma >= 0 {
		field = field[:comma]
	}
	start, err := strconv.Atoi(field)
	if err != nil {
		return 0, failure.Wrap(UnreadableDiff, "hunk start "+strconv.Quote(field), err)
	}
	if start == 0 {
		start = 1 // an empty side starts at 0; its first line, if any, is line 1
	}
	return start, nil
}

// LineCounts is how many lines a change adds and removes; a binary file has none.
type LineCounts struct {
	Added, Removed int
	Binary         bool
}

// IsBinary guesses whether a file is not text, as git does: a zero byte early on.
func IsBinary(content []byte) bool {
	start := content
	if len(start) > 8000 {
		start = start[:8000]
	}
	return bytes.IndexByte(start, 0) >= 0
}
