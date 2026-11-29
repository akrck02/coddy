package highlight

import (
	"sync"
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

// The frame and the highlighting in the background colour tokens at once; run with -race.
func TestAPaletteColoursTheSameFromManyGoroutinesAtOnce(test *testing.T) {
	plain, keyword := draw2d.Color{1, 1, 1, 1}, draw2d.Color{1, 0, 0, 1}
	palette := NewPalette(map[Role]draw2d.Color{Plain: plain, Keyword: keyword})
	const goroutines = 8
	wrong := make(chan chroma.TokenType, goroutines)
	var group sync.WaitGroup
	for range goroutines {
		group.Go(func() {
			for kind := range chroma.StandardTypes {
				if palette.Colour(kind) != palette.RoleColour(RoleOf(kind)) {
					wrong <- kind
					return
				}
			}
			if palette.Colour(chroma.Keyword+99) != keyword {
				wrong <- chroma.Keyword + 99
			}
		})
	}
	group.Wait()
	close(wrong)
	for kind := range wrong {
		test.Errorf("%v is not coloured by its role when coloured from many goroutines", kind)
	}
}
