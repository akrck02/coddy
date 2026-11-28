package git

import (
	"context"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"strconv"
	"strings"
)

// Changes lists the files a development changed since it left the base; git stops once stop is
// cancelled.
func Changes(stop context.Context, repository string, comparison versioncontrol.Comparison) ([]versioncontrol.Change, error) {
	arguments := []string{"diff", "--name-status", "-z", "-M", "--no-ext-diff", "--no-textconv", comparison.MergeBase}
	if !comparison.OnDisk() {
		arguments = append(arguments, comparison.Last())
	}
	output, err := runStoppable(stop, repository, append(arguments, "--")...)
	if err != nil {
		return nil, err
	}
	changes := parseNameStatus(splitNull(output))
	if !comparison.OnDisk() {
		return changes, nil
	}
	untracked, err := runStoppable(stop, repository, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return changes, err
	}
	for _, path := range splitNull(untracked) {
		changes = append(changes, versioncontrol.Change{Status: versioncontrol.Added, Path: path, OldPath: path, Untracked: true})
	}
	return changes, nil
}

// parseNameStatus reads `git diff --name-status -z`: a status, then one path, or two for a rename
// or a copy (where it was, where it is).
func parseNameStatus(fields []string) []versioncontrol.Change {
	var changes []versioncontrol.Change
	for index := 0; index < len(fields); {
		code := fields[index]
		index++
		if code == "" || index >= len(fields) {
			break
		}
		change := versioncontrol.Change{Status: versioncontrol.StatusOf(code[0])}
		if change.Status == versioncontrol.Renamed || change.Status == versioncontrol.Copied {
			if index+1 >= len(fields) {
				break
			}
			change.OldPath, change.Path = fields[index], fields[index+1]
			index += 2
		} else {
			change.Path = fields[index]
			change.OldPath = change.Path
			index++
		}
		changes = append(changes, change)
	}
	return changes
}

// everyLine is a context large enough to show a whole file in one hunk, so the diff has every line
// of both sides and a reader can fold the unchanged ones itself.
const everyLine = "--unified=1000000"

// Diff compares one changed file between the base and the working tree or the last commit (or
// Head), keeping every line.
func Diff(repository string, comparison versioncontrol.Comparison, change versioncontrol.Change) (versioncontrol.FileDiff, error) {
	arguments := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "-M", everyLine, comparison.MergeBase}
	if !comparison.OnDisk() {
		arguments = append(arguments, comparison.Last())
	}
	arguments = append(arguments, "--", change.Path)
	if change.OldPath != change.Path {
		arguments = append(arguments, change.OldPath)
	}
	output, err := run(repository, arguments...)
	if err != nil {
		return versioncontrol.FileDiff{}, err
	}
	return versioncontrol.ParseUnifiedDiff(output)
}

// CountLines counts the lines each changed file adds and removes, by its path now. New files git
// does not know yet are not counted here: they are counted from their text. Git stops once stop is
// cancelled.
func CountLines(stop context.Context, repository string, comparison versioncontrol.Comparison) (map[string]versioncontrol.LineCounts, error) {
	arguments := []string{"diff", "--numstat", "-z", "-M", "--no-ext-diff", "--no-textconv", comparison.MergeBase}
	if !comparison.OnDisk() {
		arguments = append(arguments, comparison.Last())
	}
	output, err := runStoppable(stop, repository, append(arguments, "--")...)
	if err != nil {
		return nil, err
	}
	return parseNumStat(splitNull(output)), nil
}

// parseNumStat reads `git diff --numstat -z`: "added\tremoved\tpath", or for a rename
// "added\tremoved\t" followed by where it was and where it is, as fields of their own.
func parseNumStat(fields []string) map[string]versioncontrol.LineCounts {
	counts := map[string]versioncontrol.LineCounts{}
	for index := 0; index < len(fields); index++ {
		parts := strings.SplitN(fields[index], "\t", 3)
		if len(parts) < 3 {
			continue
		}
		path := parts[2]
		if path == "" { // a rename: the old path, then the new one
			if index+2 >= len(fields) {
				break
			}
			path = fields[index+2]
			index += 2
		}
		if parts[0] == "-" {
			counts[path] = versioncontrol.LineCounts{Binary: true}
			continue
		}
		added, _ := strconv.Atoi(parts[0])
		removed, _ := strconv.Atoi(parts[1])
		counts[path] = versioncontrol.LineCounts{Added: added, Removed: removed}
	}
	return counts
}

// BlobsAt lists the content id of every file in a commit, by path: two files with the same id
// have the same text. Git stops once stop is cancelled.
func BlobsAt(stop context.Context, repository, revision string) (map[string]string, error) {
	output, err := runStoppable(stop, repository, "ls-tree", "-r", "-z", "--full-tree", "--end-of-options", revision)
	if err != nil {
		return nil, err
	}
	blobs := map[string]string{}
	for _, entry := range splitNull(output) {
		// "<mode> blob <id>\t<path>"
		meta, path, found := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if found && len(fields) == 3 {
			blobs[path] = fields[2]
		}
	}
	return blobs, nil
}
