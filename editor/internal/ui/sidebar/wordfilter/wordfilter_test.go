package wordfilter

import (
	"slices"
	"testing"
)

func TestATextIsFoundByEachWordInAnyOrderAndCase(test *testing.T) {
	if !Matches("LAMP src", "src/harbour/Lamp.go") {
		test.Fatal("the words, in another order and case, did not match")
	}
	if Matches("lamp tower", "src/harbour/Lamp.go") {
		test.Fatal("a word the text lacks matched")
	}
	if !Matches("  ", "anything") {
		test.Fatal("an empty filter left a text out")
	}
}

func TestFoundKeepsTheMatchesInTheirOrder(test *testing.T) {
	found := Found("go", []string{"b.go", "readme.md", "a.go"})
	if !slices.Equal(found, []string{"b.go", "a.go"}) {
		test.Fatalf("found %v", found)
	}
}
