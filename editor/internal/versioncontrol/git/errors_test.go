package git

import (
	"errors"
	"testing"
)

func TestEachErrorCarriesItsCode(test *testing.T) {
	_, notReadOnly := run(".", "commit")
	_, failed := run(test.TempDir(), "rev-parse", "HEAD")
	cases := []struct {
		name string
		err  error
		code error
	}{
		{"a command off the read-only list", notReadOnly, CommandNotReadOnly},
		{"git failing outside a repository", failed, CommandFailed},
	}
	for _, kind := range cases {
		if !errors.Is(kind.err, kind.code) {
			test.Errorf("%s gave %v, want the code %v", kind.name, kind.err, kind.code)
		}
	}
}
