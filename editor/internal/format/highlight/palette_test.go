package highlight

import (
	"testing"

	"github.com/akrck02/go-renderer/draw2d"
	"github.com/alecthomas/chroma/v2"
)

func TestATokenIsColouredByItsRoleAndOneWithoutAColourByPlain(test *testing.T) {
	plain, keyword, number := draw2d.Color{1, 1, 1, 1}, draw2d.Color{1, 0, 0, 1}, draw2d.Color{0, 0, 1, 1}
	palette := NewPalette(map[Role]draw2d.Color{Plain: plain, Keyword: keyword, Number: number})
	// the last kind is none of chroma's standard ones, as a lexer of its own may give
	cases := map[chroma.TokenType]draw2d.Color{
		chroma.KeywordDeclaration: keyword, chroma.LiteralNumberFloat: number,
		chroma.LiteralString: plain, chroma.Text: plain, chroma.Keyword + 99: keyword,
	}
	for kind, want := range cases {
		if colour := palette.Colour(kind); colour != want {
			test.Errorf("%v is coloured %v, want %v", kind, colour, want)
		}
	}
}
