package review

import (
	"fmt"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// overviewRow is what a project's row of the overview says, made when the project is read again
// or a file of it is marked, not in every frame: a frame only draws it.
type overviewRow struct {
	// madeFor is what the words were made from: the project as read, and the marks
	madeFor rowKey
	// id names the row's button: the project's path
	id string
	// where is the branch and its base; files, added and removed its changes, "" for none
	where, files, added, removed string
	viewed, total                int
	// progress is viewed of total as words, and paint the bar of it, made once per row
	progress string
	paint    func(area draw2d.Rectangle, drawing *draw2d.List)
}

// rowKey is what a project's row is made from: a project read again is a new one, and marks
// counts the files marked or unmarked (Reviewed.Edits), so the row is made again when either
// changes.
type rowKey struct {
	project *project.Project
	marks   int
}

// heading is what the overview's heading counts, which its words are made from.
type heading struct{ total, projects, viewed int }

// BuildInsteadOfAFile shows the overview while no file is open, when anything changed.
func (review *Mode) BuildInsteadOfAFile(context *ui.Context) bool {
	if len(review.models.Projects.ChangedFiles()) == 0 {
		return false
	}
	review.buildOverview(context)
	return true
}

// buildOverview lists each changed project, its branch, its changes and how much was viewed.
func (review *Mode) buildOverview(context *ui.Context) {
	palette := context.Theme
	look := review.models.Appearance.Look()
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow()}, ui.Look{Fill: look.Editor}, func() {
		context.ScrollArea("overview", ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Height: ui.Grow(), Padding: ui.PadXY(40, 32), Gap: 6}, func() {
			counted := review.countOverview()
			context.Text("Review", ui.TextStyle{Size: palette.HeadingSize, Weight: draw2d.Bold})
			context.Text(review.headingWords.Of(counted, headingWordsOf), ui.TextStyle{Color: palette.InkSoft})
			context.Caption("⌘⇧V marks the file open as viewed and opens the next one · ⌘⇧N / ⌘⇧M go through the changed files · ⇧⇧ finds any file")
			context.Box(ui.Layout{Height: ui.Fixed(16)}, nil)
			for index, project := range review.models.Workspace.Projects {
				if len(project.Changes) > 0 {
					review.buildOverviewRow(context, index, project)
				}
			}
			if counted.total == 0 && review.models.Workspace.Reading() == 0 {
				context.Caption("Nothing changed against the base in the projects open.")
			}
		})
	})
}

// countOverview counts the changed files, the projects with changes and the files viewed, from
// the rows, so a frame walks no file.
func (review *Mode) countOverview() heading {
	var counted heading
	for _, project := range review.models.Workspace.Projects {
		if len(project.Changes) == 0 {
			continue
		}
		row := review.rowOf(project)
		counted.total += row.total
		counted.viewed += row.viewed
		counted.projects++
	}
	return counted
}

// headingWordsOf is the line under the overview's title.
func headingWordsOf(counted heading) string {
	return fmt.Sprintf("%d changed files in %d projects · %d viewed", counted.total, counted.projects, counted.viewed)
}

// rowOf is a project's row, made again only when the project was read again or marks changed.
func (review *Mode) rowOf(project *project.Project) *overviewRow {
	key := rowKey{project: project, marks: review.reviewed.Edits()}
	row, found := review.rows[key.project]
	if found && row.madeFor == key {
		return row
	}
	if !found {
		review.forgetRowsOfProjectsGone()
		row = &overviewRow{}
		row.paint = func(area draw2d.Rectangle, drawing *draw2d.List) { review.paintProgress(row, area, drawing) }
		review.rows[project] = row
	}
	row.fill(key, review.reviewed)
	return row
}

// forgetRowsOfProjectsGone drops the rows of projects no longer open, read again since.
func (review *Mode) forgetRowsOfProjectsGone() {
	if review.rows == nil {
		review.rows = map[*project.Project]*overviewRow{}
	}
	open := map[*project.Project]bool{}
	for _, project := range review.models.Workspace.Projects {
		open[project] = true
	}
	for project := range review.rows {
		if !open[project] {
			delete(review.rows, project)
		}
	}
}

// fill makes the row's words for what it is made from.
func (row *overviewRow) fill(key rowKey, reviewed *Reviewed) {
	project := key.project
	row.madeFor, row.id = key, "project "+project.Path
	row.viewed, row.total = reviewed.Progress(project)
	row.progress = fmt.Sprintf("%d/%d", row.viewed, row.total)
	row.where = project.Branch
	if project.Base != "" {
		row.where = fmt.Sprintf("%s ← %s · %d commits", project.Branch, project.Base, project.Ahead)
	}
	row.files = fmt.Sprintf("%d files", len(project.Changes))
	added, removed := project.TotalCounts()
	row.added, row.removed = "", ""
	if added > 0 {
		row.added = fmt.Sprintf("+%d", added)
	}
	if removed > 0 {
		row.removed = fmt.Sprintf("−%d", removed)
	}
}

// buildOverviewRow is a changed project's row: its name, branch, changes and progress; clicking
// it opens its first file not viewed yet.
func (review *Mode) buildOverviewRow(context *ui.Context, index int, project *project.Project) {
	palette := context.Theme
	look := review.models.Appearance.Look()
	row := review.rowOf(project)
	normal := ui.Look{Fill: palette.Surface, Radius: 8, Border: look.Hover, BorderWidth: 1}
	hovered := normal
	hovered.Fill = look.Hover
	layout := ui.Layout{Width: ui.Grow(), Padding: ui.PadXY(16, 12), Gap: 16, AlignY: ui.Center}
	if context.Clickable(row.id, layout, ui.Looks{Normal: normal, Hovered: hovered, Pressed: hovered}, func() {
		context.IconSized("git-branch", 16, palette.InkQuiet)
		context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 2}, func() {
			context.Text(project.Name, ui.TextStyle{Weight: draw2d.Medium})
			context.Text(row.where, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet})
		})
		buildCounts(context, row)
		buildProjectProgress(context, row)
	}) {
		review.openFirstUnviewedOf(index)
	}
}

// buildCounts says how many files a project changed, and the lines added and removed.
func buildCounts(context *ui.Context, row *overviewRow) {
	palette := context.Theme
	context.Text(row.files, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft})
	if row.added != "" {
		context.Text(row.added, ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Mono, Color: palette.Positive})
	}
	if row.removed != "" {
		context.Text(row.removed, ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Mono, Color: palette.Danger})
	}
}

// buildProjectProgress is a bar of the files viewed in a project, green once all are, and their count.
func buildProjectProgress(context *ui.Context, row *overviewRow) {
	palette := context.Theme
	context.Paint(ui.Layout{Width: ui.Fixed(progressWidth), Height: ui.Fixed(progressHeight)}, row.paint)
	context.Text(row.progress, ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Mono, Color: progressColour(palette, row)})
}

const (
	// progressWidth and progressHeight are the size of a project's bar of progress, in pixels
	progressWidth  = 64
	progressHeight = 4
)

// paintProgress paints a row's bar: the track, then the part viewed.
func (review *Mode) paintProgress(row *overviewRow, area draw2d.Rectangle, drawing *draw2d.List) {
	look := review.models.Appearance.Look()
	drawing.Rectangle(area, progressHeight/2, look.Hover.Mix(look.Theme.Ink, 0.12), draw2d.Color{}, 0)
	if row.viewed > 0 {
		done := area
		done.Width = area.Width * float32(row.viewed) / float32(max(row.total, 1))
		drawing.Rectangle(done, progressHeight/2, progressColour(look.Theme, row), draw2d.Color{}, 0)
	}
}

// progressColour is quiet while files are left to view, and positive once all are.
func progressColour(palette ui.Theme, row *overviewRow) draw2d.Color {
	if row.viewed == row.total {
		return palette.Positive
	}
	return palette.InkQuiet
}

// openFirstUnviewedOf opens a project's first changed file not viewed yet, or its first one.
func (review *Mode) openFirstUnviewedOf(project int) {
	var first *workspace.FileReference
	for _, file := range review.models.Projects.ChangedFiles() {
		if file.Project != project {
			continue
		}
		if first == nil {
			chosen := file
			first = &chosen
		}
		if !review.IsViewed(file) {
			first = &file
			break
		}
	}
	if first != nil {
		review.window.Reveal(*first)
		review.models.Keyboard.Focus = pane.ViewerFocus
	}
}
