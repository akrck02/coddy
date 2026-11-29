package git

import (
	"context"
	"strings"
)

// remote is the remote pull requests are fetched from.
const remote = "origin"

// Fetch brings head and base from origin and gives head's commit and the base as origin's branch.
// It only adds objects and refs under .git; files and branches stay as they are.
// TODO(akrck02): another remote than origin, for a fork's pull request.
func (control) Fetch(stop context.Context, repository, head, base string) (headCommit, baseRef string, err error) {
	if _, err := execute(stop, repository, "fetch", "--no-tags", "--quiet", "--end-of-options", remote, head, base); err != nil {
		return "", "", err
	}
	output, err := run(repository, "rev-parse", "--verify", "--quiet", "FETCH_HEAD^{commit}")
	if err != nil {
		return "", "", err
	}
	return strings.TrimSpace(string(output)), remote + "/" + base, nil
}
