package jvm

import (
	"regexp"
	"slices"

	"github.com/akrck02/coddy/editor/internal/language"
)

// Imports tells whether a Java or Kotlin file surely names a declaration (navigation.Mentions):
// both import names by package, so a file in the declaration's package, or importing it, does.
var Imports = imports{}

type imports struct{}

// importingLanguages are the server languages whose files import names by package.
var importingLanguages = []string{"java", "kotlin"}

// Names tells whether the text of a Java or Kotlin file names the declaration of name, which the
// text of declaration declares.
func (imports) Names(path, text, declaration, name string) bool {
	file, _ := language.Of(path) // a file of no language imports nothing
	if !slices.Contains(importingLanguages, file.ServerLanguage) {
		return false
	}
	return namesDeclaration(text, packageOf(declaration), name)
}

// packageLine is a Java or Kotlin file's package.
var packageLine = regexp.MustCompile(`(?m)^\s*package\s+([\w.]+)`)

// packageOf is the package a file's text declares, "" for none.
func packageOf(text string) string {
	if found := packageLine.FindStringSubmatch(text); found != nil {
		return found[1]
	}
	return ""
}

// namesDeclaration tells whether a file's text surely names a declaration: imports it or its package, or is in it.
func namesDeclaration(text, declaredIn, name string) bool {
	if declaredIn == "" {
		return false
	}
	if packageOf(text) == declaredIn {
		return true
	}
	imported := regexp.MustCompile(`(?m)^\s*import\s+(?:static\s+)?` + regexp.QuoteMeta(declaredIn) +
		`\.(?:` + regexp.QuoteMeta(name) + `\b|\*)`)
	return imported.MatchString(text)
}
