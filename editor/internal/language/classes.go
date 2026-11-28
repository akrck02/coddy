package language

// ClassKind is what a class file declares under its own name, as an IDE marks it: a class, an
// interface, a Kotlin object… A language that has classes reads it (language/jvm for Java and Kotlin).
type ClassKind int

const (
	UnknownKind ClassKind = iota
	ClassDeclaration
	InterfaceDeclaration
	EnumDeclaration
	AnnotationDeclaration
	RecordDeclaration
	ObjectDeclaration // a Kotlin object
	NoClass           // read, and declares nothing under its name: a file of functions
)

// Letter is the letter IntelliJ marks a kind of class with; "" for a kind it does not mark.
func (kind ClassKind) Letter() string {
	return letters[kind]
}

var letters = map[ClassKind]string{
	ClassDeclaration:      "C",
	InterfaceDeclaration:  "I",
	EnumDeclaration:       "E",
	AnnotationDeclaration: "@",
	RecordDeclaration:     "R",
	ObjectDeclaration:     "O",
}
