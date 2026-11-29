package window

import (
	"path/filepath"

	"github.com/akrck02/coddy/editor/internal/format"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
)

// The window is the servers' Host: what follows is what they ask of it.

// InSight tells whether a project is shown in the sidebar, so a server for the whole window reads it.
func (application *Window) InSight(project *project.Project) bool {
	return !application.hidden(project)
}

// servedFile is the file open as its server is told it: none unless it is on disk and editable.
func (application *Window) servedFile() fleet.OpenFile {
	view := &application.viewer
	if !view.IsOpen() || view.Project == nil {
		return fleet.OpenFile{}
	}
	open := fleet.OpenFile{Project: view.Project.Path}
	if view.Document == nil || !view.Document.Editable {
		return open
	}
	open.Path = filepath.Join(view.Project.Path, filepath.FromSlash(view.Reference.Path))
	open.Document, open.Buffer = view.Document, view.Edit
	return open
}

// LeftOutCount is how many projects of the window some server leaves out.
func (application *Window) LeftOutCount() int {
	count := 0
	for _, project := range application.workspace.Projects {
		if application.servers.CannotImport(project.Path) != "" {
			count++
		}
	}
	return count
}

// LeftOut says why the servers leave a project out, for the sidebar's mark; "" when none does.
func (application *Window) LeftOut(project int) string {
	if project < 0 || project >= len(application.workspace.Projects) {
		return ""
	}
	why := application.servers.CannotImport(application.workspace.Projects[project].Path)
	if why == "" {
		return ""
	}
	return format.Capitalised(why) + ". Its uses are found by their text, marked ?."
}

// ShowServers shows the servers panel.
func (application *Window) ShowServers() { application.serversPanel.Open() }

// ShowServerFiles lists the files language servers wrote in a project in the finder's panel, to
// open any of them.
func (application *Window) ShowServerFiles(project int) {
	if project < 0 || project >= len(application.workspace.Projects) {
		return
	}
	var files []finder.Use
	for _, file := range application.workspace.Projects[project].ServerFiles {
		// the reader cannot tell who wrote a file outside it: it says what it saw
		note := "new while " + file.Server + " ran: by it, or by you outside the reader"
		if file.Existed {
			note = "changed while " + file.Server + " ran: by it, or by you outside the reader"
		}
		files = append(files, finder.Use{Project: project, Path: file.Path, Line: 1, Text: note})
	}
	application.finder.ShowUses(application, "the files servers wrote", files)
}
