package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
)

// paintFolderIcons draws a project's or folder's chevron and icon, and returns its name's text.
func paintFolderIcons(painter painting, row Row, text rowText, iconTop float32) rowText {
	palette, iconTheme := painter.context.Theme, painter.look.Icons
	chevron := theme.Icon{Name: "chevron-right", Ink: palette.InkQuiet, Opacity: 1}
	if row.Expanded {
		chevron.Name = "chevron-down"
	}
	if iconTheme != nil {
		chevron.Picture = iconTheme.ChevronPicture(row.Expanded)
	}
	controls.DrawIcon(painter.drawing, painter.look, chevron, text.x, iconTop, treeIconSize)
	text.x += treeIconSize + 4
	name, ink := folderIcon(row, painter.look)
	folder := theme.Icon{Name: name, Ink: ink, Opacity: 1}
	switch {
	case row.Kind == ProjectRow:
		folder, text.weight = theme.Icon{Name: projectIcon(painter.projects, row.Project), Ink: palette.InkQuiet, Opacity: 1}, draw2d.Medium
	case iconTheme != nil: // an icon theme draws folders by their name, as Zed does: roles are Lucide's
		folder.Picture = iconTheme.FolderPicture(row.Label, row.Expanded)
	}
	if row.Role == tree.ModuleFolder {
		text.weight = draw2d.Medium
	}
	controls.DrawIcon(painter.drawing, painter.look, folder, text.x, iconTop, treeIconSize)
	text.x += treeIconSize + 7
	return text
}

// projectIcon is a project's icon: a branch for a repository, a folder for a plain folder.
func projectIcon(projects []*project.Project, project int) string {
	if project < len(projects) && projects[project].IsPlainFolder() {
		return "folder"
	}
	return "git-branch"
}

// paintFileIcons draws a file's mark and icon, and returns its name's text.
func paintFileIcons(painter painting, row Row, decoration Decoration, text rowText, iconTop float32) rowText {
	palette := painter.context.Theme
	// a mode's mark takes the room of a folder's chevron
	switch decoration.Mark {
	case OpenMark:
		painter.drawing.Icon("circle", text.x, iconTop, treeIconSize, palette.InkQuiet)
	case DoneMark:
		text.ink = palette.InkQuiet
		painter.drawing.Icon("circle-check", text.x, iconTop, treeIconSize, palette.InkSoft)
	}
	text.x += treeIconSize + 4
	text.label = paintFileIcon(painter, row, text, iconTop)
	text.x += treeIconSize + 7
	// tinted as Zed's project panel does; where every file changed, colour is kept for the counts
	if row.Status != versioncontrol.Unchanged && decoration.Tinted {
		text.ink = controls.StatusColour(palette, row.Status)
	}
	return text
}

// declaration is what a file declares under its own name; false when the window reads none.
func (painter painting) declaration(file workspace.FileReference) (tree.Declaration, bool) {
	if painter.declarations == nil {
		return tree.Declaration{}, false
	}
	return painter.declarations.Declaration(file)
}

// paintFileIcon draws a file's icon and returns its listed name: a file read as one declaration is
// listed by it, its badge in place of the icon.
func paintFileIcon(painter painting, row Row, text rowText, iconTop float32) string {
	quiet := text.ink == painter.context.Theme.InkQuiet
	reference := workspace.FileReference{Project: row.Project, Path: row.Path}
	if declared, found := painter.declaration(reference); found {
		paintDeclarationBadge(painter.drawing, painter.look, declared, text.x, iconTop, treeIconSize, quiet)
		return declared.Name
	}
	icon := controls.FileIcon(row.Label, painter.look)
	if quiet {
		icon = icon.Faded()
	}
	controls.DrawIcon(painter.drawing, painter.look, icon, text.x, iconTop, treeIconSize)
	return text.label
}

// folderIcon is a folder's icon and tint by its Java role: sources blue, tests green, resources apart.
func folderIcon(row Row, look theme.Look) (string, draw2d.Color) {
	quiet := look.Theme.InkQuiet
	open := row.Expanded
	switch row.Role {
	case tree.ModuleFolder:
		return "package", look.Syntax.RoleColour(highlight.Function)
	case tree.SourceRoot:
		return "folder-code", look.Syntax.RoleColour(highlight.Function)
	case tree.TestRoot:
		return "folder-code", look.Syntax.RoleColour(highlight.String)
	case tree.ResourceRoot:
		return "folder-cog", look.Syntax.RoleColour(highlight.Number)
	case tree.TestResourceRoot:
		return "folder-cog", look.Syntax.RoleColour(highlight.String)
	case tree.PackageFolder:
		return "folder-dot", quiet
	}
	if open {
		return "folder-open", quiet
	}
	return "folder", quiet
}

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
