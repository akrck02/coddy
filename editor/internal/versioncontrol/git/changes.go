package git

import (
	"context"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"strconv"
	"strings"
)

// Changes lists the files a development changed since it left the base.
func (control) Changes(stop context.Context, repository string, comparison versioncontrol.Comparison) ([]versioncontrol.Change, error) {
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

// parseNameStatus reads `git diff --name-status -z`: a status, then a path, or two for a rename or copy.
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

// everyLine is a context large enough to keep a whole file in one hunk, for the reader to fold.
const everyLine = "--unified=1000000"

// Diff compares one changed file with the base, keeping every line.
func (control) Diff(repository string, comparison versioncontrol.Comparison, change versioncontrol.Change) (versioncontrol.FileDiff, error) {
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

// CountLines counts the lines each changed file adds and removes, by its current path; untracked
// files are not counted here.
func (control) CountLines(stop context.Context, repository string, comparison versioncontrol.Comparison) (map[string]versioncontrol.LineCounts, error) {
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

// parseNumStat reads `git diff --numstat -z`: "added\tremoved\tpath", or for a rename the two
// paths as fields of their own.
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

// ContentIDs lists the content id of every file in a commit, by path.
func (control) ContentIDs(stop context.Context, repository, revision string) (map[string]string, error) {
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
