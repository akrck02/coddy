package highlight

import (
	"github.com/akrck02/go-renderer/draw2d"
	"github.com/alecthomas/chroma/v2"
)

// Role is what a piece of code is, in the words an editor's theme colours it by (Zed's).
type Role string

const (
	Plain       Role = "text"
	Keyword     Role = "keyword"
	String      Role = "string"
	Escape      Role = "string.escape"
	Function    Role = "function"
	TypeName    Role = "type"
	Comment     Role = "comment"
	DocComment  Role = "comment.doc"
	Number      Role = "number"
	Constant    Role = "constant"
	Boolean     Role = "boolean"
	Attribute   Role = "attribute"
	Property    Role = "property"
	Variable    Role = "variable"
	Punctuation Role = "punctuation"
	Operator    Role = "operator"
	Tag         Role = "tag"
	Title       Role = "title"
	Namespace   Role = "namespace"
	Preprocess  Role = "preproc"
	Label       Role = "label"
)

// Palette gives each kind of token its role's colour. It is read only once made, so the frame and
// the highlighting in the background share it without a lock.
type Palette struct {
	colours map[Role]draw2d.Color
	// byKind is the colour of each of chroma's standard kinds, worked out once
	byKind map[chroma.TokenType]draw2d.Color
}

// NewPalette makes a palette from a colour per role; Plain colours whatever has no role of its own.
func NewPalette(colours map[Role]draw2d.Color) *Palette {
	palette := &Palette{colours: colours, byKind: make(map[chroma.TokenType]draw2d.Color, len(chroma.StandardTypes))}
	for kind := range chroma.StandardTypes {
		palette.byKind[kind] = palette.RoleColour(RoleOf(kind))
	}
	return palette
}

// Colour is the colour of a kind of token.
func (palette *Palette) Colour(kind chroma.TokenType) draw2d.Color {
	if colour, known := palette.byKind[kind]; known {
		return colour
	}
	return palette.RoleColour(RoleOf(kind))
}

var exactRoles = map[chroma.TokenType]Role{
	chroma.KeywordConstant:       Boolean,
	chroma.KeywordType:           TypeName,
	chroma.KeywordNamespace:      Keyword,
	chroma.NameFunction:          Function,
	chroma.NameFunctionMagic:     Function,
	chroma.NameClass:             TypeName,
	chroma.NameException:         TypeName,
	chroma.NameBuiltin:           TypeName,
	chroma.NameBuiltinPseudo:     TypeName,
	chroma.NameDecorator:         Attribute,
	chroma.NameAttribute:         Attribute,
	chroma.NameTag:               Tag,
	chroma.NameConstant:          Constant,
	chroma.NameEntity:            Constant,
	chroma.NameNamespace:         Namespace,
	chroma.NameProperty:          Property,
	chroma.NameLabel:             Label,
	chroma.NameVariable:          Variable,
	chroma.NameVariableClass:     Variable,
	chroma.NameVariableGlobal:    Variable,
	chroma.NameVariableInstance:  Variable,
	chroma.LiteralStringEscape:   Escape,
	chroma.LiteralStringInterpol: Escape,
	chroma.LiteralStringDoc:      DocComment,
	chroma.CommentSpecial:        DocComment,
	chroma.CommentPreproc:        Preprocess,
	chroma.CommentPreprocFile:    Preprocess,
	chroma.GenericHeading:        Title,
	chroma.GenericSubheading:     Title,
	chroma.Punctuation:           Punctuation,
}

// kindRoles are the roles of chroma tokens known only by their kind: looked up by subcategory
// (strings, numbers), then by category (keywords, comments, operators).
var kindRoles = map[chroma.TokenType]Role{
	chroma.LiteralString: String,
	chroma.LiteralNumber: Number,
	chroma.Keyword:       Keyword,
	chroma.Comment:       Comment,
	chroma.Operator:      Operator,
}

// RoleOf finds the role of a chroma token: by its exact type first, then by its kind.
func RoleOf(kind chroma.TokenType) Role {
	if role, found := exactRoles[kind]; found {
		return role
	}
	if role, found := kindRoles[kind.SubCategory()]; found {
		return role
	}
	if role, found := kindRoles[kind.Category()]; found {
		return role
	}
	return Plain
}

// RoleColour is the colour of a role, or Plain's when it has none.
func (palette *Palette) RoleColour(role Role) draw2d.Color {
	if colour, found := palette.colours[role]; found {
		return colour
	}
	return palette.colours[Plain]
}
