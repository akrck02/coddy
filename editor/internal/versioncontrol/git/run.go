// Package git reads git repositories through the git command and changes nothing they hold. Two
// exceptions: Fetch adds a pull request's objects and refs under .git, and git diff may rewrite
// .git/index's cached file stamps (see readOnlyCommands).
package git

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/failure"
)

// readOnlyCommands are the only git commands run. None changes a file, a ref or what is staged,
// but `git diff` against a commit rewrites .git/index once when a file's stamp changed and its
// text did not (a touch, or the same text saved again): it refreshes the stamps the index keeps,
// even with --no-optional-locks. A second diff then writes nothing.
var readOnlyCommands = map[string]bool{
	"cat-file":     true,
	"diff":         true,
	"grep":         true,
	"ls-files":     true,
	"ls-tree":      true,
	"merge-base":   true,
	"rev-list":     true,
	"rev-parse":    true,
	"symbolic-ref": true,
}

// safetyOptions keep git from taking optional locks or starting other programs while it reads.
var safetyOptions = []string{
	"--no-optional-locks",
	"--no-pager",
	"-c", "core.fsmonitor=false",
	"-c", "core.quotepath=off",
	"-c", "color.ui=false",
	"-c", "diff.external=",
}

func run(repository string, arguments ...string) ([]byte, error) {
	return runStoppable(context.Background(), repository, arguments...)
}

// runStoppable is run, its process killed once stop is cancelled.
func runStoppable(stop context.Context, repository string, arguments ...string) ([]byte, error) {
	if len(arguments) == 0 || !readOnlyCommands[arguments[0]] {
		return nil, CommandNotReadOnly
	}
	return execute(stop, repository, arguments...)
}

// execute runs any git command with the safety options; only runStoppable and Fetch call it.
func execute(stop context.Context, repository string, arguments ...string) ([]byte, error) {
	if err := stop.Err(); err != nil {
		return nil, err
	}
	command := exec.CommandContext(stop, "git", append(append([]string{}, safetyOptions...), arguments...)...)
	command.Dir = repository
	command.Env = append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
		"LC_ALL=C",
	)
	var output, errorOutput bytes.Buffer
	command.Stdout = &output
	command.Stderr = &errorOutput
	if err := command.Run(); err != nil {
		if stopped := stop.Err(); stopped != nil {
			return nil, stopped
		}
		message := strings.TrimSpace(errorOutput.String())
		if message == "" {
			message = err.Error()
		}
		return output.Bytes(), failure.Wrap(CommandFailed, "git "+arguments[0]+": "+message, err)
	}
	return output.Bytes(), nil
}

// runText is run with the output as a string, without its trailing new line.
func runText(repository string, arguments ...string) (string, error) {
	output, err := run(repository, arguments...)
	return strings.TrimSpace(string(output)), err
}

// Control is git as a version control, with every optional power.
var Control = control{}

// Marker is what a git repository holds at its root.
const Marker = ".git"

type control struct{}

var (
	_ versioncontrol.VersionControl = Control
	_ versioncontrol.History        = Control
	_ versioncontrol.Counter        = Control
	_ versioncontrol.Fingerprinter  = Control
	_ versioncontrol.Searcher       = Control
	_ versioncontrol.Fetcher        = Control
	_ versioncontrol.FolderLister   = Control
	_ versioncontrol.StateStamper   = Control
)
