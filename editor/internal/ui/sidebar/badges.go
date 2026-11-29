package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
)

// paintDeclarationBadge draws what a file declares as IntelliJ does: its letter in a round badge.
func paintDeclarationBadge(drawing *draw2d.List, look theme.Look, declared tree.Declaration, x, y, size float32, quiet bool) {
	colour := look.Syntax.RoleColour(highlight.Role(declared.Role))
	if quiet {
		colour = colour.WithAlpha(0.5)
	}
	badge := draw2d.Rectangle{X: x, Y: y, Width: size, Height: size}
	drawing.Rectangle(badge, size/2, colour.WithAlpha(colour[3]*0.22), colour, 1.2)
	letterSize := size * 0.7
	drawing.Text(declared.Letter, x+size*0.5-letterSize*0.3, y+size*0.5+letterSize*0.36, letterSize, draw2d.Bold, colour)
}
