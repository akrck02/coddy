// Package statusbar is the bar at the bottom of the window: where the development stands, its
// projects and changed files, how far a mode's work has gone, and where the open file's branch
// stands against its base. It shows the facts it is given, and makes its words only when they change.
package statusbar

import (
	"strconv"

	"github.com/akrck02/coddy/editor/internal/project"

	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// Facts are what the bar says, as the window knows them this frame.
type Facts struct {
	Loading                       int // projects being read
	ChangedFiles, ChangedProjects int
	Projects                      int
	Progress                      Progress
	Branch                        Branch // the open file's; none when its Base is ""
	CommitsOnly, ReadOnly         bool
}

// Progress is how far the mode on has gone in its work, and its words; none when Total is 0.
type Progress struct {
	Done, Total int
	Words       string
}

// Branch is where a project's branch stands: its name, its base and how far ahead it is.
type Branch struct {
	Name, Base string
	Ahead      int
}

// BranchOf is where a project's branch stands; none for a plain folder, which has no branch.
func BranchOf(project *project.Project) Branch {
	if project.Base == "" || project.IsPlainFolder() {
		return Branch{}
	}
	return Branch{Name: project.Branch, Base: project.Base, Ahead: project.Ahead}
}

// Counted is when a mode's progress was counted: after how many listings, in which mode.
type Counted struct {
	Listings int
	Mode     any
}

// ProgressOf is a mode's progress, counted again only when it was counted at another time: count
// is the costly counting.
func (bar *Bar) ProgressOf(at Counted, count func() Progress) Progress {
	return bar.counted.Of(at, func(Counted) Progress { return count() })
}

// Bar is the status bar, with its words kept until what they say changes.
type Bar struct {
	loading, files, filesWords kept.Value[int, string]
	projects, projectsWords    kept.Value[[2]int, string]
	progress                   kept.Value[[2]int, string]
	branch, branchWords        kept.Value[Branch, string]
	// counted is the mode's progress as counted last, as it changes far less often than frames
	counted     kept.Value[Counted, Progress]
	progressBar progressBar
}

// barHeight is the bar's height, in pixels.
const barHeight = 28

// Build draws the bar with the facts of this frame; servers draws the servers' button in it.
func (bar *Bar) Build(context *ui.Context, look theme.Look, facts Facts, servers func(context *ui.Context)) {
	palette := context.Theme
	small := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft}
	context.Box(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(barHeight), Padding: ui.PadXY(14, 0), Gap: 16, AlignY: ui.Center}, func() {
		bar.buildCounts(context, look, small, facts)
		if facts.Loading > 0 {
			context.Text(bar.loading.Of(facts.Loading, readingWords), small)
		}
		context.Spacer()
		if facts.Branch.Base != "" {
			bar.buildBranch(context, small, facts.Branch)
		}
		if facts.CommitsOnly {
			context.Text("commits only", ui.TextStyle{Size: palette.SmallTextSize, Color: palette.Warning})
		}
		servers(context)
		if facts.ReadOnly {
			context.Text("read-only", small)
		}
	})
}

// buildCounts says, each with its icon, how many files changed, in how many of the projects, and
// how far the mode's work has gone; their tooltips say it in words.
func (bar *Bar) buildCounts(context *ui.Context, look theme.Look, small ui.TextStyle, facts Facts) {
	counted := func(icon, text, words string, more func()) {
		// a place the pointer can rest on, for the tooltip: a plain box's would name the menu's button
		context.Clickable(words, ui.Layout{Gap: 5, AlignY: ui.Center}, ui.Looks{}, func() {
			context.IconSized(icon, 13, context.Theme.InkQuiet)
			if more != nil {
				more()
			}
			context.Text(text, small)
		})
		context.Tooltip(words)
	}
	projects := [2]int{facts.ChangedProjects, facts.Projects}
	counted("file-diff", bar.files.Of(facts.ChangedFiles, strconv.Itoa), bar.filesWords.Of(facts.ChangedFiles, changedFilesWords), nil)
	counted("folder-git-2", bar.projects.Of(projects, fraction), bar.projectsWords.Of(projects, projectsWords), nil)
	if progress := facts.Progress; progress.Total > 0 {
		counted("eye", bar.progress.Of([2]int{progress.Done, progress.Total}, fraction), progress.Words, func() {
			bar.progressBar.build(context, look, progress.Done, progress.Total)
		})
	}
}

// progressBar is a small bar of how far the mode's work has gone, green once it is done. It keeps
// what it shows this frame for its painting, which is made once: a frame that shows the bar
// allocates nothing for it.
type progressBar struct {
	viewed, total int
	colour, track draw2d.Color
	painting      func(area draw2d.Rectangle, drawing *draw2d.List)
}

// build lays out the bar showing viewed of total.
func (shown *progressBar) build(context *ui.Context, look theme.Look, viewed, total int) {
	palette := context.Theme
	shown.viewed, shown.total = viewed, total
	shown.colour, shown.track = palette.InkQuiet, look.Hover.Mix(palette.Ink, 0.12)
	if viewed == total {
		shown.colour = palette.Positive
	}
	if shown.painting == nil {
		shown.painting = shown.paint
	}
	context.Paint(ui.Layout{Width: ui.Fixed(56), Height: ui.Fixed(4)}, shown.painting)
}

// paint draws the bar in its area, as build left it.
func (shown *progressBar) paint(area draw2d.Rectangle, drawing *draw2d.List) {
	drawing.Rectangle(area, 2, shown.track, draw2d.Color{}, 0)
	if shown.viewed > 0 {
		done := area
		done.Width = area.Width * float32(shown.viewed) / float32(shown.total)
		drawing.Rectangle(done, 2, shown.colour, draw2d.Color{}, 0)
	}
}

// buildBranch says where the open file's branch stands against its base.
func (bar *Bar) buildBranch(context *ui.Context, small ui.TextStyle, branch Branch) {
	context.Box(ui.Layout{Gap: 6, AlignY: ui.Center}, func() {
		context.IconSized("git-branch", 12, context.Theme.InkQuiet)
		context.Text(bar.branch.Of(branch, branchWords), small)
	})
	context.Tooltip(bar.branchWords.Of(branch, aheadWords))
}
