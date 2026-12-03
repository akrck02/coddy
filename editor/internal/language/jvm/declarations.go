package jvm

import (
	"regexp"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project/tree"
)

var declaration = regexp.MustCompile(`(?m)^[ \t]*(?:(?:public|private|protected|internal|abstract|final|sealed|open|static|data|inner|value|fun|strictfp|non-sealed)\s+)*(@interface|annotation\s+class|enum\s+class|enum|interface|record|class|object)\s+([A-Za-z_][A-Za-z0-9_]*)`)

// Declarations shows a Java or Kotlin file by what it declares under its own name, as IntelliJ
// does (tree.Declarations).
var Declarations = declarations{}

type declarations struct{}

// declaringExtensions are the extensions of the files that each declare one thing named as the file.
var declaringExtensions = []string{".java", ".kt"}

// badge is a kind of declaration's letter, and the code role IntelliJ tints it with.
type badge struct{ letter, role string }

// badges are the kinds of declaration by their keyword, as one stands in the source.
var badges = map[string]badge{
	"class":            {"C", "function"},
	"interface":        {"I", "string"},
	"enum":             {"E", "number"},
	"enum class":       {"E", "number"},
	"@interface":       {"@", "string"},
	"annotation class": {"@", "string"},
	"record":           {"R", "keyword"},
	"object":           {"O", "type"},
}

// Reads tells whether a file is a Java or Kotlin source, by its extension as written.
func (declarations) Reads(path string) bool {
	_, found := declaringExtension(path)
	return found
}

// Declared is what the start of a Java or Kotlin source declares under its own name.
func (declarations) Declared(path string, head []byte) (tree.Declaration, bool) {
	extension, found := declaringExtension(path)
	if !found {
		return tree.Declaration{}, false
	}
	name := strings.TrimSuffix(tree.BaseName(path), extension)
	for _, match := range declaration.FindAllSubmatch(head, -1) {
		if string(match[2]) != name {
			continue
		}
		kind := badges[strings.Join(strings.Fields(string(match[1])), " ")]
		return tree.Declaration{Name: name, Letter: kind.letter, Role: kind.role}, true
	}
	return tree.Declaration{}, false
}

// declaringExtension is the extension that makes a file declare one thing named as it, if one does.
func declaringExtension(path string) (string, bool) {
	for _, extension := range declaringExtensions {
		if strings.HasSuffix(path, extension) {
			return extension, true
		}
	}
	return "", false
}

// withoutDeclaringExtension is a file's name without the extension that makes it one declaration.
func withoutDeclaringExtension(name string) string {
	extension, _ := declaringExtension(name) // another file keeps its whole name
	return strings.TrimSuffix(name, extension)
}
