package languageserver

import "testing"

func TestColumnsCountUTF16UnitsBothWays(test *testing.T) {
	line := "a😀b"
	if units := UTF16Column(line, 2); units != 3 {
		test.Errorf("two characters are %d units, want 3", units)
	}
	if characters := CharacterColumn(line, 3); characters != 2 {
		test.Errorf("three units are %d characters, want 2", characters)
	}
}

func TestAFileURIRoundTrips(test *testing.T) {
	path := "/work/my repo/Main.java"
	if back := PathOf(FileURI(path)); back != path {
		test.Errorf("%q came back as %q", path, back)
	}
	if PathOf("jdt://contents/rt.jar/java.lang/String.class") != "" {
		test.Error("a jar's URI was taken for a file")
	}
}
