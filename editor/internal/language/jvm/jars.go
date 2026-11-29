package jvm

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
)

// Jars finds, among the open projects, the source of a class a server points into a jar
// (navigation.Libraries): in a workspace of many repositories, each is often the others' jar.
var Jars = jars{}

type jars struct{}

// SourceOf is the source file of a class among the projects, and the line (from 0) and character
// where the name is declared: the jar's lines need not be the source's.
func (jars) SourceOf(projects []*project.Project, uri, name string, jarLine int) (path string, line, column int, found bool) {
	packageName, class, isJar := classInJar(uri)
	if !isJar {
		return "", 0, 0, false
	}
	source, found := sourceOfClass(projects, strings.ReplaceAll(packageName, ".", "/"), class)
	if !found {
		return "", 0, 0, false
	}
	lines := document.Lines(source)
	line = declarationLine(lines, name, jarLine)
	if line < len(lines) {
		column = max(wordColumn(lines[line], name), 0)
	}
	return source, line, column, true
}

// NameOf names the class a location in a jar is in ("org.sea.Wave in a jar"); "" for another place.
func (jars) NameOf(uri string) string {
	packageName, class, isJar := classInJar(uri)
	if !isJar {
		return ""
	}
	return packageName + "." + class + " in a jar"
}

// classInJar reads the package and outer class of a jdt://contents/ or jar:…!/ location, such as
// ("org.lighthouse.lamp", "Lamp").
func classInJar(uri string) (packageName, class string, found bool) {
	var file string
	if rest, isJdt := strings.CutPrefix(uri, "jdt://contents/"); isJdt {
		rest, _, _ = strings.Cut(rest, "?")
		parts := strings.Split(rest, "/")
		if len(parts) < 3 {
			return "", "", false
		}
		packageName, file = parts[len(parts)-2], parts[len(parts)-1]
	} else if _, inside, isJar := strings.Cut(uri, "!/"); isJar && strings.HasPrefix(uri, "jar:") {
		slash := strings.LastIndex(inside, "/")
		if slash < 0 {
			return "", "", false
		}
		packageName, file = strings.ReplaceAll(inside[:slash], "/", "."), inside[slash+1:]
	}
	class, _, _ = strings.Cut(withoutDeclaringExtension(strings.TrimSuffix(file, ".class")), "$")
	if packageName == "" || class == "" {
		return "", "", false
	}
	return packageName, class, true
}

// sourceOfClass is the source of a class in a folder of packages: Class.java, Class.kt, Name.kt for
// NameKt, or else any Kotlin file there that declares it.
func sourceOfClass(projects []*project.Project, folder, class string) (string, bool) {
	kotlin := kotlinExtension()
	var names []string
	for _, extension := range declaringExtensions {
		names = append(names, class+extension)
	}
	if facade, isFacade := strings.CutSuffix(class, "Kt"); isFacade && facade != "" {
		names = append(names, facade+kotlin)
	}
	for _, name := range names {
		if source, found := sourceOf(projects, folder+"/"+name); found {
			return source, true
		}
	}
	declared := typeDeclaration(class)
	for _, project := range projects {
		for _, file := range project.Files {
			if !strings.HasSuffix(file, kotlin) || !inPackageFolder(file, folder) {
				continue
			}
			full := filepath.Join(project.Path, filepath.FromSlash(file))
			if text, err := os.ReadFile(full); err == nil && declared.Match(text) {
				return full, true
			}
		}
	}
	return "", false
}

// inPackageFolder tells whether a file of a project is right inside a folder of packages.
func inPackageFolder(file, folder string) bool {
	parent := path.Dir("/" + file)
	return parent == "/"+folder || strings.HasSuffix(parent, "/"+folder)
}

// typeDeclaration finds where a type is declared, in Java or Kotlin.
func typeDeclaration(name string) *regexp.Regexp {
	return regexp.MustCompile(`\b(class|interface|enum|record|@interface|object|typealias)\s+` + regexp.QuoteMeta(name) + `\b`)
}

// memberDeclaration finds where a Kotlin function or property is declared, an extension's included.
func memberDeclaration(name string) *regexp.Regexp {
	return regexp.MustCompile(`\b(fun|val|var)\s+(<[^>]*>\s*)?([\w<>?, ]+\.)?` + regexp.QuoteMeta(name) + `\b`)
}

// sourceOf is the open project file whose path ends with a class's path, main sources first.
func sourceOf(projects []*project.Project, classPath string) (string, bool) {
	var other string
	for _, project := range projects {
		for _, file := range project.Files {
			if file != classPath && !strings.HasSuffix(file, "/"+classPath) {
				continue
			}
			full := filepath.Join(project.Path, filepath.FromSlash(file))
			if strings.Contains(file, "src/main/") {
				return full, true
			}
			if other == "" {
				other = full
			}
		}
	}
	return other, other != ""
}

// declarationLine is the line, from 0, where a name is declared in a Java or Kotlin source, falling
// back to the jar's line or the first line past the imports that holds it.
func declarationLine(lines []string, name string, jarLine int) int {
	for _, declared := range []*regexp.Regexp{typeDeclaration(name), memberDeclaration(name)} {
		for number, line := range lines {
			if declared.MatchString(line) {
				return number
			}
		}
	}
	if jarLine < len(lines) && wordColumn(lines[jarLine], name) >= 0 {
		return jarLine
	}
	for number, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "package ") {
			continue
		}
		if wordColumn(line, name) >= 0 {
			return number
		}
	}
	return min(jarLine, max(len(lines)-1, 0))
}

// wordColumn is the character where a name first stands as a whole word in a line; -1 if nowhere.
func wordColumn(line, name string) int {
	if name == "" {
		return -1
	}
	whole := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
	at := whole.FindStringIndex(line)
	if at == nil {
		return -1
	}
	return len([]rune(line[:at[0]]))
}

// kotlinExtension is the extension of Kotlin's files.
func kotlinExtension() string {
	kotlin, _ := language.Named(language.Kotlin) // the table holds Kotlin, as its test checks
	return kotlin.Extensions[0]
}
