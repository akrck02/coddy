package tree

// Declarations reads what a file declares under its own name, for the tree to show it by:
// language/jvm's shows Lamp.java, declaring an interface, as "Lamp" with an "I".
type Declarations interface {
	// Reads tells whether a file's name says it declares one thing named as it; only those are read.
	Reads(path string) bool
	// Declared is what the start of a file declares; false when it declares nothing under its name.
	Declared(path string, head []byte) (Declaration, bool)
}

// Declaration is a file shown by what it declares under its own name.
type Declaration struct {
	Name   string // the row's label in place of the file's name: "Lamp"
	Letter string // the badge's letter: "I"
	Role   string // the code theme's role the badge is tinted with: "string"
}
