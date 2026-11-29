package sidebar

import (
	"fmt"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Mark is what a file row shows before its icon.
type Mark int

const (
	NoMark   Mark = iota
	OpenMark      // an empty circle: still to do
	DoneMark      // a ticked circle, the name quiet: done
)

// Ink is a colour of the theme a decoration is drawn in.
type Ink int

const (
	QuietInk Ink = iota
	WarningInk
	PositiveInk
	DangerInk
)

func (ink Ink) colour(palette ui.Theme) draw2d.Color {
	switch ink {
	case WarningInk:
		return palette.Warning
	case PositiveInk:
		return palette.Positive
	case DangerInk:
		return palette.Danger
	}
	return palette.InkQuiet
}

// Word is a short text on the right of a row.
type Word struct {
	Text string
	Ink  Ink
	// Status tells that the word says how files changed, so it hides with git's status
	Status bool
}

// Progress is a small bar of how much of a project is done.
type Progress struct {
	Done, Total int
	Ink         Ink
}

// Decoration is what a row shows besides its name.
type Decoration struct {
	Mark     Mark
	Tinted   bool      // the name in its status's colour
	Words    []Word    // on the right, from the right edge leftwards
	Progress *Progress // left of the words
	Dot      bool      // a folder holding changes
}

// withoutStatus is a decoration without what tells how files changed: tint, dot and status words.
func (decoration Decoration) withoutStatus() Decoration {
	decoration.Tinted, decoration.Dot = false, false
	var words []Word
	for _, word := range decoration.Words {
		if !word.Status {
			words = append(words, word)
		}
	}
	decoration.Words = words
	return decoration
}

// rightSide draws small words on a row's right, from right to left.
type rightSide struct {
	painter  painting
	right    float32
	baseline float32
}

// text draws words in a colour left of what is already drawn.
func (side *rightSide) text(words string, colour draw2d.Color) {
	small := side.painter.context.Theme.SmallTextSize
	width := side.painter.context.Measurer().MeasureText(words, small, draw2d.Mono, 1).Width
	side.right -= width
	side.painter.drawing.Text(words, side.right, side.baseline, small, draw2d.Mono, colour)
	side.right -= 8
}

// paintRight paints a row's right side, right to left, and returns where it ends.
func (sidebar *Sidebar) paintRight(painter painting, row Row, index int, right, baseline, top float32) float32 {
	palette := painter.context.Theme
	side := &rightSide{painter: painter, right: right, baseline: baseline}
	switch row.Kind {
	case FileRow:
		if painter.window.Unsaved(workspace.FileReference{Project: row.Project, Path: row.Path}) {
			side.text("●", palette.InkSoft)
		}
		if row.Status == versioncontrol.Unchanged || !sidebar.ShowsStatus() {
			return side.right
		}
		side.text(row.Status.Letter(), controls.StatusColour(palette, row.Status))
	case ProjectRow:
		if !painter.projects[row.Project].Loaded {
			side.text("…", palette.InkQuiet)
			return side.right
		}
		sidebar.paintServerBadge(side, row, index, top)
		sidebar.paintLeftOutMark(side, row, index, top)
		if row.Changed == 0 {
			return side.right
		}
	case FolderRow:
	default:
		return side.right
	}
	paintDecoration(side, sidebar.decorations[index], top)
	return side.right
}

// decorate is what the mode adds to a row, without git's status where it is hidden.
func (sidebar *Sidebar) decorate(row Row) Decoration {
	decoration := sidebar.listing.Decorate(row)
	if sidebar.ShowsStatus() {
		return decoration
	}
	return decoration.withoutStatus()
}

// ShowsStatus tells whether rows say how files changed: unless hidden, and always when only changes are listed.
func (sidebar *Sidebar) ShowsStatus() bool {
	return !sidebar.HidesStatus || sidebar.listing.ChangesOnly()
}

// paintDecoration paints what the mode adds on a row's right: words, a bar of progress and a dot.
func paintDecoration(side *rightSide, decoration Decoration, top float32) {
	palette := side.painter.context.Theme
	drawing := side.painter.drawing
	for _, word := range decoration.Words {
		side.text(word.Text, word.Ink.colour(palette))
	}
	if progress := decoration.Progress; progress != nil {
		bar := draw2d.Rectangle{X: side.right - 28, Y: top + RowHeight/2 - 1.5, Width: 28, Height: 3}
		drawing.Rectangle(bar, 1.5, side.painter.look.Hover.Mix(palette.Ink, 0.12), draw2d.Color{}, 0)
		if progress.Total > 0 && progress.Done > 0 {
			done := bar
			done.Width = bar.Width * float32(progress.Done) / float32(progress.Total)
			drawing.Rectangle(done, 1.5, progress.Ink.colour(palette), draw2d.Color{}, 0)
		}
		side.right -= 36
	}
	if decoration.Dot {
		dot := draw2d.Rectangle{X: side.right - 6, Y: top + RowHeight/2 - 3, Width: 6, Height: 6}
		drawing.Rectangle(dot, 3, palette.Warning.WithAlpha(0.8), draw2d.Color{}, 0)
		side.right -= 14
	}
}

// serverBadge says which language servers wrote files in a project and how many, "jdtls · 4"; "" for none.
func serverBadge(project *project.Project) string {
	counts := map[string]int{}
	for _, file := range project.ServerFiles {
		counts[file.Server]++
	}
	var parts []string
	for server, count := range counts {
		parts = append(parts, fmt.Sprintf("%s · %d", server, count))
	}
	sort.Strings(parts)
	return strings.Join(parts, "  ")
}

// paintServerBadge draws a project's dashed badge of server files, keeps where it is for a click,
// and moves the row's right side left of it.
func (sidebar *Sidebar) paintServerBadge(side *rightSide, row Row, index int, top float32) {
	words := sidebar.serverBadges[index]
	if words == "" {
		return
	}
	palette := side.painter.context.Theme
	small := palette.SmallTextSize
	width := side.painter.context.Measurer().MeasureText(words, small, draw2d.Mono, 1).Width + 12
	box := draw2d.Rectangle{X: side.right - width, Y: top + 4, Width: width, Height: RowHeight - 8}
	paintDashedBox(side.painter.drawing, box, palette.InkQuiet.WithAlpha(0.7))
	side.painter.drawing.Text(words, box.X+6, side.baseline, small, draw2d.Mono, palette.InkQuiet)
	sidebar.marks[markPlace{index, serverBadgeMark}] = [2]float32{box.X, box.Right()}
	side.right = box.X - 8
}

// paintDashedBox draws a rectangle's outline in dashes, one pixel thick.
func paintDashedBox(drawing *draw2d.List, box draw2d.Rectangle, colour draw2d.Color) {
	const dash, gap = 3, 2
	for x := box.X; x < box.Right(); x += dash + gap {
		length := min(dash, box.Right()-x)
		drawing.Rectangle(draw2d.Rectangle{X: x, Y: box.Y, Width: length, Height: 1}, 0, colour, draw2d.Color{}, 0)
		drawing.Rectangle(draw2d.Rectangle{X: x, Y: box.Bottom() - 1, Width: length, Height: 1}, 0, colour, draw2d.Color{}, 0)
	}
	for y := box.Y; y < box.Bottom(); y += dash + gap {
		length := min(dash, box.Bottom()-y)
		drawing.Rectangle(draw2d.Rectangle{X: box.X, Y: y, Width: 1, Height: length}, 0, colour, draw2d.Color{}, 0)
		drawing.Rectangle(draw2d.Rectangle{X: box.Right() - 1, Y: y, Width: 1, Height: length}, 0, colour, draw2d.Color{}, 0)
	}
}

// leftOutIcon is the size of a left-out project's mark, in pixels.
const leftOutIcon = 13

// paintLeftOutMark draws the crossed-out bolt of a project the servers leave out, keeping its place.
func (sidebar *Sidebar) paintLeftOutMark(side *rightSide, row Row, index int, top float32) {
	window, marks := side.painter.window.(LeftOuter)
	if !marks || window.LeftOut(row.Project) == "" {
		return
	}
	x := side.right - leftOutIcon
	side.painter.drawing.Icon("zap-off", x, top+(RowHeight-leftOutIcon)/2, leftOutIcon, side.painter.context.Theme.Warning)
	sidebar.marks[markPlace{index, leftOutMark}] = [2]float32{x - 3, x + leftOutIcon + 3}
	side.right = x - 8
}
