package formatted

import (
	"strings"

	"github.com/akrck02/go-renderer/draw2d"
)

// Shape is a piece of a formatted text, a run of words or a filled box, placed from its top-left.
type Shape struct {
	Area      draw2d.Rectangle
	Text      string
	size      float32
	weight    draw2d.Weight
	colour    draw2d.Color
	radius    float32
	strike    bool
	underline bool
}

// Paint paints a run of words, with its line under or through it, or a box.
func Paint(drawing *draw2d.List, piece Shape, placed draw2d.Rectangle) {
	if piece.Text == "" {
		drawing.Rectangle(placed, piece.radius, piece.colour, draw2d.Color{}, 0)
		return
	}
	baseline := placed.Y + placed.Height/2 + piece.size*0.32
	drawing.Text(piece.Text, placed.X, baseline, piece.size, piece.weight, piece.colour)
	width := strings.TrimRight(piece.Text, " ")
	line := draw2d.Rectangle{X: placed.X, Width: placed.Width * float32(len(width)) / float32(max(len(piece.Text), 1)), Height: 1}
	switch {
	case piece.underline:
		line.Y = baseline + 2
		drawing.Rectangle(line, 0, piece.colour.WithAlpha(0.5), draw2d.Color{}, 0)
	case piece.strike:
		line.Y = baseline - piece.size*0.3
		drawing.Rectangle(line, 0, piece.colour, draw2d.Color{}, 0)
	}
}
