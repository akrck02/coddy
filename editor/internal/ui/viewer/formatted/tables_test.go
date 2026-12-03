package formatted

import (
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/format/markdown"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// letterMeasurer measures 7 pixels a letter, and code, wider, 9.
type letterMeasurer struct{}

func (letterMeasurer) MeasureText(text string, _ float32, weight draw2d.Weight, _ float32) draw2d.TextMetrics {
	letter := float32(7)
	if weight == draw2d.Mono {
		letter = 9
	}
	return draw2d.TextMetrics{Width: float32(len([]rune(text))) * letter, Ascent: 10, Descent: 3}
}

func (letterMeasurer) HasIcon(string) bool { return false }

// tableText lays a Markdown table out in a width and gives back the words it drew.
func tableText(source string, width float32) []Shape {
	context := ui.NewWithMeasurer(letterMeasurer{})
	look := theme.Find(theme.BuiltIn(), theme.DefaultDark, true).Look
	layout := &formatter{context: context, palette: context.Theme, look: look, width: width, codeSize: 13, charWidth: 9}
	for _, block := range markdown.Parse(source) {
		layout.block(block)
	}
	var words []Shape
	for _, each := range layout.shapes {
		if strings.TrimSpace(each.Text) != "" {
			words = append(words, each)
		}
	}
	return words
}

func TestNoWordOfATableIsDrawnOverAnother(test *testing.T) {
	table := "| File | Purpose |\n|---|---|\n" +
		"| `AGENTS.md` | The general rules: communication, names, functions, errors, structure, tests |\n" +
		"| `templates/CLAUDE.md` | Template for each project's own file |\n" +
		"| averyveryveryverylongwordwithoutanyspace | Copies the rules |\n"
	for _, width := range []float32{600, 300, 160} {
		words := tableText(table, width)
		for first, one := range words {
			oneRight := one.Area.X + letterMeasurer{}.MeasureText(strings.TrimRight(one.Text, " "), 0, one.weight, 0).Width
			if oneRight > width+1 {
				test.Errorf("at %v pixels, %q reaches %v, past the table", width, one.Text, oneRight)
			}
			for _, other := range words[first+1:] {
				if one.Area.Y != other.Area.Y {
					continue
				}
				otherRight := other.Area.X + letterMeasurer{}.MeasureText(strings.TrimRight(other.Text, " "), 0, other.weight, 0).Width
				if one.Area.X < otherRight && other.Area.X < oneRight {
					test.Errorf("at %v pixels, %q and %q are drawn over each other", width, one.Text, other.Text)
				}
			}
		}
	}
}

// Code goes on at its spaces, so only its longest word holds its column wide.
func TestLongCodeInACellLeavesTheOtherColumnsWhole(test *testing.T) {
	table := "| Id | Check |\n|---|---|\n| R1 | test: `a file takes the icon of its name, then of its longest extension` |\n"
	for _, word := range tableText(table, 620) { // the code fits the page, not its column
		if word.Text == "I" || word.Text == "R" {
			test.Errorf("%q was cut out of a short word: the id column was squeezed", word.Text)
		}
	}
}

func TestCodeCutAtItsSpacesHasOneShadeALine(test *testing.T) {
	context := ui.NewWithMeasurer(letterMeasurer{})
	look := theme.Find(theme.BuiltIn(), theme.DefaultDark, true).Look
	layout := &formatter{context: context, palette: context.Theme, look: look, width: 200, codeSize: 13, charWidth: 9}
	for _, block := range markdown.Parse("`one two three four five six seven eight`") {
		layout.block(block)
	}
	shades, lines := 0, map[float32]bool{}
	for _, each := range layout.shapes {
		if each.Text == "" && each.colour == look.Hover {
			shades++
		}
		if strings.TrimSpace(each.Text) != "" {
			lines[each.Area.Y] = true
		}
	}
	if shades != len(lines) {
		test.Errorf("the code on %d lines has %d shades, want one a line", len(lines), shades)
	}
}
