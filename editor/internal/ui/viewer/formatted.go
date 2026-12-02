package viewer

import (
	"math"
	"strings"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/text"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/ui/viewer/formatted"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// formattedText is a Markdown file shown as it reads: whether the file open is Markdown, whether
// it shows formatted, and its text laid out last.
type formattedText struct {
	markdown bool
	on       bool
	laidOut  *formatting
}

// isMarkdownPath tells whether a path names a Markdown file, by its extension.
func isMarkdownPath(path string) bool {
	known, _ := language.Of(path) // a file of no language is not Markdown
	return known.Name == language.Markdown
}

// Formatted tells whether the file is shown formatted, as its Markdown reads, instead of as text.
func (view *Viewer) Formatted() bool {
	return view.formatted.on && view.formatted.markdown && view.Document != nil && !view.Document.Binary
}

// buildFormatSwitch is the header's eye: on, the file shows formatted; off, as its text.
func (view *Viewer) buildFormatSwitch(context *ui.Context) {
	tip := "Show it formatted"
	if view.Formatted() {
		tip = "Show its text, to edit it"
	}
	if context.ToolButton("eye", "", tip, view.Formatted()) {
		view.formatted.on = !view.formatted.on
		view.List.Offset, view.List.OffsetX = 0, 0
	}
}

// formattedMargin is the room around a formatted text; formattedWidth its widest, to read easily.
const (
	formattedMargin = 32
	formattedWidth  = 820
)

// formatting is a text laid out formatted, kept while its text, width and colours stay the same.
type formatting struct {
	source    document.TextVersion
	width     float32
	look      draw2d.Color
	syntax    *highlight.Palette // the theme's colours of code, so another theme lays it out again
	charWidth float32
	shapes    []formatted.Shape
	height    float32
}

// sourceOf is the text of a document: as its buffer is edited, or as it was read when it has none.
func sourceOf(shown *document.Document, buffer *text.Buffer) string {
	if buffer != nil {
		lines := make([]string, buffer.LineCount())
		for index := range lines {
			lines[index] = buffer.Line(index)
		}
		return strings.Join(lines, "\n")
	}
	if shown.Editable {
		return shown.Text
	}
	lines := make([]string, len(shown.NewLines))
	for index, line := range shown.NewLines {
		lines[index] = line.Text()
	}
	return strings.Join(lines, "\n")
}

// layOut lays a document's text out for the width of an area, in a font, unless it was already.
func (markdown *formattedText) layOut(context *ui.Context, look theme.Look, area draw2d.Rectangle, font codeFont, shown *document.Document, buffer *text.Buffer) *formatting {
	width := min(area.Width-2*formattedMargin-pane.ScrollBarWidth, formattedWidth)
	source := document.VersionOf(shown, buffer)
	if cached := markdown.laidOut; cached != nil && cached.source == source && cached.width == width && cached.look == look.Editor && cached.syntax == look.Syntax &&
		cached.charWidth == font.charWidth {
		return cached
	}
	shapes, height := formatted.LayOut(context, look, max(width, 120), font.size, font.charWidth, sourceOf(shown, buffer))
	markdown.laidOut = &formatting{source: source, width: width, look: look.Editor, syntax: look.Syntax, charWidth: font.charWidth, shapes: shapes, height: height}
	return markdown.laidOut
}

// buildFormatted shows the text formatted, scrolling as the code does.
func (view *Viewer) buildFormatted(context *ui.Context, window Window) {
	view.List.Margin = 0 // the formatted text keeps its own margin
	if laidOut := view.formatted.laidOut; laidOut != nil {
		view.List.Count = int(math.Ceil(float64((laidOut.height + 2*formattedMargin) / view.List.RowHeight)))
	}
	view.List.Width = 0
	if !window.ModalOpen() {
		keys := *view.models.Keys
		view.List.Follow(context, keys, context.Theme.ScrollStep)
		if x, y := context.Pointer(); keys.Clicked() && view.List.Area.Contains(x, y) {
			window.FocusViewer()
		}
	}
	context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func(area draw2d.Rectangle, drawing *draw2d.List) {
		view.List.Place(area)
		look := view.models.Appearance.Look()
		laidOut := view.formatted.layOut(context, look, area, view.font, view.Document, view.Editing.Buffer)
		view.List.Count = int(math.Ceil(float64((laidOut.height + 2*formattedMargin) / view.List.RowHeight)))
		drawing.PushClip(area)
		laidOut.paint(drawing, area, view.List.Offset)
		view.List.PaintBar(drawing, look.ScrollThumb)
		drawing.PopClip()
	})
}

// paint paints the shapes in sight of an area, scrolled down by offset.
func (laidOut *formatting) paint(drawing *draw2d.List, area draw2d.Rectangle, offset float32) {
	left := area.X + max((area.Width-pane.ScrollBarWidth-laidOut.width)/2, formattedMargin)
	top := area.Y + formattedMargin - offset
	for _, piece := range laidOut.shapes {
		placed := piece.Area
		placed.X, placed.Y = placed.X+left, placed.Y+top
		if placed.Bottom() < area.Y || placed.Y > area.Bottom() {
			continue
		}
		formatted.Paint(drawing, piece, placed)
	}
}

// FormattedWords are the words the formatted text paints, in order, for tests.
func (view *Viewer) FormattedWords() string {
	if view.formatted.laidOut == nil {
		return ""
	}
	var words strings.Builder
	for _, piece := range view.formatted.laidOut.shapes {
		words.WriteString(piece.Text)
	}
	return words.String()
}
