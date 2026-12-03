package jvm

import "testing"

func TestAFileNamesADeclarationByItsImportOrItsPackage(test *testing.T) {
	declaration := "package org.lighthouse;\n\npublic class Lamp {}\n"
	for text, want := range map[string]bool{
		"package org.harbour;\nimport org.lighthouse.Lamp;\n":      true,
		"package org.harbour\nimport org.lighthouse.*\n":           true,
		"package org.lighthouse;\n":                                true,
		"package org.harbour;\nimport org.lighthouse.LampStore;\n": false,
		"package org.harbour;\nimport org.quay.Lamp;\n":            false,
	} {
		if got := Imports.Names("Harbour.java", text, declaration, "Lamp"); got != want {
			test.Errorf("%q names Lamp: %t, want %t", text, got, want)
		}
	}
	if Imports.Names("harbour.go", "package org.lighthouse;\n", declaration, "Lamp") {
		test.Error("a Go file is read as if it imported by package")
	}
}
