package document

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/text"
)

func TestATextVersionChangesWithAnEditOnly(test *testing.T) {
	read := &Document{Text: "a lamp"}
	buffer := text.New(read.Text)
	before := VersionOf(read, buffer)
	if VersionOf(read, buffer) != before {
		test.Fatal("the same text gave two versions")
	}
	buffer.Insert("red ")
	if VersionOf(read, buffer) == before {
		test.Fatal("an edit kept the version")
	}
	if VersionOf(read, nil) == VersionOf(&Document{Text: "a lamp"}, nil) {
		test.Fatal("another document read gave the same version")
	}
}
