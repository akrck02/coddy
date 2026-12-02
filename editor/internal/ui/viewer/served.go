package viewer

import "github.com/akrck02/coddy/editor/internal/languageserver/fleet"

// ServedFile is the file open as its server is told it: none unless it is on disk and editable.
func (view *Viewer) ServedFile() fleet.OpenFile {
	if !view.IsOpen() || view.Project == nil {
		return fleet.OpenFile{}
	}
	open := fleet.OpenFile{Project: view.Project.Path}
	if view.Document == nil || !view.Document.Editable {
		return open
	}
	open.Path = view.Path()
	open.Document, open.Buffer = view.Document, view.Editing.Buffer
	return open
}
