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

// IsMarkdown tells whether the file open is written in Markdown, and so can be shown formatted.
func (view *Viewer) IsMarkdown() bool { return view.markdown }

// isMarkdownPath tells whether a path names a Markdown file, by its extension.
func isMarkdownPath(path string) bool {
	known, _ := language.Of(path) // a file of no language is not Markdown
	return known.Name == language.Markdown
}

// Formatted tells whether the file is shown formatted, as its Markdown reads, instead of as text.
func (view *Viewer) Formatted() bool {
	return view.formatted && view.IsMarkdown() && view.Document != nil && !view.Document.Binary
}

// ToggleFormatted shows a Markdown file formatted, or as its text.
func (view *Viewer) ToggleFormatted() {
	view.formatted = !view.formatted
	view.List.Offset, view.List.OffsetX = 0, 0
}

// buildFormatSwitch is the header's eye: on, the file shows formatted; off, as its text.
func (view *Viewer) buildFormatSwitch(context *ui.Context) {
	tip := "Show it formatted"
	if view.Formatted() {
		tip = "Show its text, to edit it"
	}
	if context.ToolButton("eye", "", tip, view.Formatted()) {
		view.ToggleFormatted()
	}
}

// formattedMargin is the room around a formatted text; formattedWidth its widest, to read easily.
const (
	formattedMargin = 32
	formattedWidth  = 820
)

// formatting is a text laid out formatted, kept while its text, width and colours stay the same.
type formatting struct {
	source    sourceVersion
	width     float32
	look      draw2d.Color
	syntax    *highlight.Palette // the theme's colours of code, so another theme lays it out again
	charWidth float32
	shapes    []formatted.Shape
	height    float32
}

// sourceVersion names the text a layout was made of, so comparing it needs no rebuilt text.
type sourceVersion struct {
	document    *document.Document
	buffer      *text.Buffer
	editVersion int
}

// sourceNow is which text the file open has now.
func (view *Viewer) sourceNow() sourceVersion {
	now := sourceVersion{document: view.Document, buffer: view.Edit}
	if view.Edit != nil {
		now.editVersion = view.Edit.Version()
	}
	return now
}

// source is the text of the file open: as it is edited, or as it was read.
func (view *Viewer) source() string {
	if view.Edit != nil {
		lines := make([]string, view.Edit.LineCount())
		for index := range lines {
			lines[index] = view.Edit.Line(index)
		}
		return strings.Join(lines, "\n")
	}
	if view.Document.Editable {
		return view.Document.Text
	}
	lines := make([]string, len(view.Document.NewLines))
	for index, line := range view.Document.NewLines {
		lines[index] = line.Text()
	}
	return strings.Join(lines, "\n")
}

// layOutFormatted lays the text out for the width it has, unless it was already.
func (view *Viewer) layOutFormatted(context *ui.Context, window Window, area draw2d.Rectangle) *formatting {
	width := min(area.Width-2*formattedMargin-pane.ScrollBarWidth, formattedWidth)
	source, look := view.sourceNow(), window.Look()
	if cached := view.formatting; cached != nil && cached.source == source && cached.width == width && cached.look == look.Editor && cached.syntax == look.Syntax &&
		cached.charWidth == view.font.charWidth {
		return cached
	}
	shapes, height := formatted.LayOut(context, look, max(width, 120), view.font.size, view.font.charWidth, view.source())
	view.formatting = &formatting{source: source, width: width, look: look.Editor, syntax: look.Syntax, charWidth: view.font.charWidth, shapes: shapes, height: height}
	return view.formatting
}

// buildFormatted shows the text formatted, scrolling as the code does.
func (view *Viewer) buildFormatted(context *ui.Context, window Window) {
	view.List.Margin = 0 // the formatted text keeps its own margin
	if laidOut := view.formatting; laidOut != nil {
		view.List.Count = int(math.Ceil(float64((laidOut.height + 2*formattedMargin) / view.List.RowHeight)))
	}
	view.List.Width = 0
	if !window.ModalOpen() {
		keys := window.Keys()
		view.followZoom(context, keys)
		view.List.Follow(context, keys, context.Theme.ScrollStep)
		if x, y := context.Pointer(); keys.Clicked() && view.List.Area.Contains(x, y) {
			window.FocusViewer()
		}
	}
	context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Grow()}, func(area draw2d.Rectangle, drawing *draw2d.List) {
		view.List.Place(area)
		laidOut := view.layOutFormatted(context, window, area)
		view.List.Count = int(math.Ceil(float64((laidOut.height + 2*formattedMargin) / view.List.RowHeight)))
		view.paintFormatted(drawing, window.Look(), laidOut, area)
	})
}

// paintFormatted paints the shapes in sight.
func (view *Viewer) paintFormatted(drawing *draw2d.List, look theme.Look, laidOut *formatting, area draw2d.Rectangle) {
	left := area.X + max((area.Width-pane.ScrollBarWidth-laidOut.width)/2, formattedMargin)
	top := area.Y + formattedMargin - view.List.Offset
	drawing.PushClip(area)
	for _, piece := range laidOut.shapes {
		placed := piece.Area
		placed.X, placed.Y = placed.X+left, placed.Y+top
		if placed.Bottom() < area.Y || placed.Y > area.Bottom() {
			continue
		}
		formatted.Paint(drawing, piece, placed)
	}
	view.List.PaintBar(drawing, look.ScrollThumb)
	drawing.PopClip()
}

// FormattedWords are the words the formatted text paints, in order, for tests.
func (view *Viewer) FormattedWords() string {
	if view.formatting == nil {
		return ""
	}
	var words strings.Builder
	for _, piece := range view.formatting.shapes {
		words.WriteString(piece.Text)
	}
	return words.String()
}
