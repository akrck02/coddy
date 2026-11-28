package versioncontrol

import "testing"

func TestAUnifiedDiffIsNumberedOnBothSides(test *testing.T) {
	output := "diff --git a/x b/x\nindex 1..2 100644\n--- a/x\n+++ b/x\n@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n\\ No newline at end of file\n"
	diff, err := ParseUnifiedDiff([]byte(output))
	if err != nil {
		test.Fatal(err)
	}
	want := []DiffLine{{Context, 1, 1}, {Removal, 2, 0}, {Insertion, 0, 2}, {Context, 3, 3}}
	if len(diff.Lines) != len(want) {
		test.Fatalf("read %d lines, want %d", len(diff.Lines), len(want))
	}
	for index, line := range want {
		if diff.Lines[index] != line {
			test.Errorf("line %d is %+v, want %+v", index, diff.Lines[index], line)
		}
	}
}

func TestABinaryDiffIsMarked(test *testing.T) {
	diff, _ := ParseUnifiedDiff([]byte("diff --git a/x b/x\nBinary files a/x and b/x differ\n"))
	if !diff.Binary {
		test.Error("a binary diff was not marked")
	}
}
