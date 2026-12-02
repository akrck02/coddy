// Package title names the file open at the top of its pane: its project and folders as a
// breadcrumb, its name coloured by how it changed, the lines added and gone, and a check after a save.
// Beside the name, its buttons choose how the viewer shows the file.
package title

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// File is what a title names.
type File struct {
	Reference workspace.FileReference // the file, by its project in the models' workspace
	Document  *document.Document      // nil while the file is read
	// Added and Gone count the lines changed; ShowsStatus says whether the title tells how it changed
	Added, Gone int
	ShowsStatus bool
	Unsaved     bool      // edits wait to be saved
	SavedAt     time.Time // when the file was saved last, zero for never
}

// Title is a file's title. It keeps its words between frames, so an idle frame makes none.
type Title struct {
	models      pane.Models
	crumbs      kept.Value[crumbsKey, []string]
	added, gone kept.Value[int, string]
}

// New makes the title of the files of the models' workspace.
func New(models pane.Models) Title { return Title{models: models} }

// Build names a file in room pixels at most; compact drops the project and the status's word, and
// the folders nearest the file stay longest.
func (title *Title) Build(context *ui.Context, file File, room float32, compact bool) {
	title.buildPath(context, file, room, compact)
	if file.Document == nil {
		context.Caption("Reading…")
		return
	}
	if file.Document.Changed && file.ShowsStatus {
		title.buildChange(context, file, compact)
	}
}

// roomForFolders is the width left for the file's folder once the rest of the title has its room.
func roomForFolders(context *ui.Context, file File, project string, room float32, name string, compact bool) float32 {
	room -= context.TextWidth(name, ui.TextStyle{Weight: draw2d.Medium}) + 40
	if !compact {
		room -= context.TextWidth(project, ui.TextStyle{Color: context.Theme.InkQuiet}) + 20
	}
	if file.Document != nil && file.Document.Changed {
		room -= 70 // the counts
		if !compact {
			room -= 70 // the status's word
		}
	}
	return room
}

// projectName is the name of a file's project, "" while the projects are read again without it.
func (title *Title) projectName(reference workspace.FileReference) string {
	projects := title.models.Workspace.Projects
	if reference.Project < 0 || reference.Project >= len(projects) {
		return ""
	}
	return projects[reference.Project].Name
}

// buildPath writes the project, the folder and the file's name, coloured by how it changed.
func (title *Title) buildPath(context *ui.Context, file File, room float32, compact bool) {
	palette := context.Theme
	project := title.projectName(file.Reference)
	folder, name := splitPath(file.Reference.Path)
	room = roomForFolders(context, file, project, room, name, compact)
	if !compact {
		context.Text(project, ui.TextStyle{Color: palette.InkQuiet})
		controls.CrumbChevron(context)
	}
	for _, crumb := range title.crumbsOf(context, folder, room) {
		controls.CrumbText(context, crumb)
		controls.CrumbChevron(context)
	}
	nameInk := palette.Ink
	if file.Document != nil && file.Document.Changed && file.ShowsStatus {
		nameInk = controls.StatusColour(palette, file.Document.Change.Status)
	}
	context.Text(name, ui.TextStyle{Weight: draw2d.Medium, Color: nameInk})
	if file.Unsaved {
		context.Text("●", ui.TextStyle{Color: palette.InkSoft}) // changes not saved
		return
	}
	buildSavedMark(context, file.SavedAt)
}

// buildChange says how the file changed: its status, its former path, the lines added and gone.
func (title *Title) buildChange(context *ui.Context, file File, compact bool) {
	palette := context.Theme
	change := file.Document.Change
	small := palette.SmallTextSize
	context.Box(ui.Layout{Width: ui.Fixed(4)}, nil)
	if !compact {
		context.Text(statusName(change.Status), ui.TextStyle{Size: small, Color: controls.StatusColour(palette, change.Status)})
	}
	if change.OldPath != change.Path && !compact {
		context.Text("from "+change.OldPath, ui.TextStyle{Size: small, Color: palette.InkQuiet})
	}
	if file.Added > 0 {
		context.Text(title.added.Of(file.Added, addedWords), ui.TextStyle{Color: palette.Positive, Weight: draw2d.Mono, Size: small})
	}
	if file.Gone > 0 {
		context.Text(title.gone.Of(file.Gone, goneWords), ui.TextStyle{Color: palette.Danger, Weight: draw2d.Mono, Size: small})
	}
}

// The check shown after a save: how long, how long of that it fades, its size in pixels.
const (
	savedMarkTime       = 1200 * time.Millisecond
	savedMarkFade       = 600 * time.Millisecond
	savedMarkSizePixels = 14
	savedMarkFrame      = 30 * time.Millisecond
)

// buildSavedMark shows a fading check where the dot of unsaved changes was.
func buildSavedMark(context *ui.Context, savedAt time.Time) {
	shown := savedMarkAt(time.Since(savedAt))
	if shown <= 0 {
		return
	}
	context.IconSized("check", savedMarkSizePixels, context.Theme.Positive.WithAlpha(shown))
	context.RequestFrame(savedMarkFrame)
}

// savedMarkAt is the check's opacity a while after the save.
func savedMarkAt(elapsed time.Duration) float32 {
	if elapsed < 0 || elapsed >= savedMarkTime {
		return 0
	}
	fading := elapsed - (savedMarkTime - savedMarkFade)
	if fading <= 0 {
		return 1
	}
	return 1 - float32(fading)/float32(savedMarkFade)
}

// crumbWidth is what a crumb takes besides its text: padding, chevron and a 6-pixel gap each side.
const crumbWidth = 2*controls.CrumbPadding + controls.CrumbChevronSize + 2*6

// gathered stands for the folders of a breadcrumb left out for room.
const gathered = "…"

// crumbsKey is what a folder's crumbs are laid out for.
type crumbsKey struct {
	folder     string
	room, size float32
}

// crumbsOf lays a folder's crumbs out again only when the folder, room or text size changed.
func (title *Title) crumbsOf(context *ui.Context, folder string, room float32) []string {
	return title.crumbs.Of(crumbsKey{folder, room, context.Theme.TextSize}, func(key crumbsKey) []string {
		quiet := ui.TextStyle{Color: context.Theme.InkQuiet}
		width := func(text string) float32 { return context.TextWidth(text, quiet) }
		return crumbs(key.folder, width, key.room)
	})
}

// crumbs are a folder's names that fit in room pixels, nearest the file first, the rest one "…".
func crumbs(folder string, width func(string) float32, room float32) []string {
	if folder == "" {
		return nil
	}
	folders := strings.Split(strings.Trim(folder, "/"), "/")
	used, first := float32(0), len(folders)
	for first > 0 {
		next := used + width(folders[first-1]) + crumbWidth
		reserve := float32(0)
		if first > 1 {
			reserve = width(gathered) + crumbWidth // the others must still be told of
		}
		if next+reserve > room {
			break
		}
		used, first = next, first-1
	}
	var shown []string
	if first > 0 {
		shown = append(shown, gathered)
	}
	return append(shown, folders[first:]...)
}

// splitPath cuts a path into its folder and its name.
func splitPath(slashed string) (folder, name string) {
	folder, name = path.Split(slashed)
	return strings.TrimSuffix(folder, "/"), name
}

// statusName is the word for how a file changed.
func statusName(status versioncontrol.Status) string {
	switch status {
	case versioncontrol.Added:
		return "Added"
	case versioncontrol.Deleted:
		return "Deleted"
	case versioncontrol.Renamed:
		return "Renamed"
	case versioncontrol.Copied:
		return "Copied"
	case versioncontrol.TypeChanged:
		return "Type changed"
	}
	return "Modified"
}

// addedWords and goneWords are the counts of lines changed.
func addedWords(count int) string { return fmt.Sprintf("+%d", count) }
func goneWords(count int) string  { return fmt.Sprintf("−%d", count) }
