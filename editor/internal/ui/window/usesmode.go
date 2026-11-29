package window

import (
	"context"
	"github.com/akrck02/coddy/editor/internal/project/diff"
	"path/filepath"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// usesHolder is the mode that shows the uses of a name, when the reader has one; otherwise the
// finder lists them.
func (application *Window) usesHolder() (mode.UsesHolder, bool) {
	return application.usesMode, application.usesMode != nil
}

// The window is the Host of navigation's searches of uses: what follows is what they ask of it.

// ClientFor is the running server of a file of a project, by its key; reads tells whether any
// server reads the file, client is nil while it starts.
func (application *Window) ClientFor(project, path string) (*languageserver.Client, string, bool) {
	return application.servers.ClientFor(project, path)
}

// ShowUses shows the uses found so far: in the uses mode, turning it on when the search starts
// (opening), or in the finder.
func (application *Window) ShowUses(search *usesearch.Search, note string, opening bool) {
	holder, held := application.usesHolder()
	if !held {
		listed := usesearch.Listed(application, search)
		if opening {
			application.finder.ShowUsesFrom(application, "uses of "+search.Name, search.Home, listed)
		} else {
			application.finder.UpdateUses(application, listed)
		}
		application.finder.Note = note
		return
	}
	holder.SetUses(search.Name, search.Home, usesearch.ModeUses(application, search), note)
	if opening {
		application.setMode(holder)
	}
	application.markUses()
}

// NoteUses says again how the search of uses goes, its uses unchanged.
func (application *Window) NoteUses(note string) {
	if holder, held := application.usesHolder(); held {
		holder.SetUsesNote(note)
		return
	}
	application.finder.Note = note
}

// markUses gives the viewer the uses of the file open, when the uses mode is on.
func (application *Window) markUses() {
	view := &application.viewer
	if !view.IsOpen() {
		return
	}
	marked := application.usesOfFile(view.Reference)
	view.SetUses(marked)
	if len(marked) > 0 && view.Mode == viewer.FileView && view.Edit == nil {
		view.SetMode(viewer.UsesView)
	}
}

// usesOfFile are the uses to mark in a file: those of the uses mode, while it is on.
func (application *Window) usesOfFile(file workspace.FileReference) map[int][]diff.Span {
	if holder := application.powers.uses; holder != nil {
		return holder.UsesIn(file)
	}
	return nil
}

// RevealLine opens a file at a line, marked, and shows it in the sidebar.
func (application *Window) RevealLine(file workspace.FileReference, line int) {
	application.openFileAt(file, line)
	application.sidebar.RevealFile(application, file)
}

// Relist lists the files again, as what the mode lists changed.
func (application *Window) Relist() { application.sidebar.Invalidate() }

// SearchUsesAgain makes the last search of uses again, from the start.
func (application *Window) SearchUsesAgain() {
	last := application.uses.Last()
	if last == nil {
		application.toast.Say("No search to make again: press ⌥F7 on a name")
		return
	}
	application.searchUses(last.Question)
}

// UsersOf finds the declaration a use is in and who uses it, asking the file's own server. done
// gets the declaration's name and its uses; none when the use is in no declaration.
func (application *Window) UsersOf(use mode.Use, done func(declaration string, users []mode.Use)) bool {
	project := application.workspace.Projects[use.File.Project]
	path := filepath.Join(project.Path, filepath.FromSlash(use.File.Path))
	text := application.LineOf(path, use.Line-1)
	at := languageserver.Position{Line: use.Line - 1, Character: languageserver.UTF16Column(text, use.Start)}
	client, _, reads := application.servers.ClientFor(project.Path, path)
	switch {
	case !reads:
		application.toast.Say("No language server reads " + filepath.Base(path))
		return false
	case client == nil:
		application.toast.Say("The server of " + filepath.Base(path) + " is starting: try again in a moment")
		return false
	}
	application.work.Run("users of "+path, func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		defer navigation.OpenFor(client, path)()
		symbols, _ := client.Symbols(requestContext, path) // no symbols: the use is in no declaration, as told
		around, found := languageserver.Enclosing(symbols, at)
		var locations []languageserver.Location
		if found {
			locations, _ = client.References(requestContext, path, around.Selection.Start) // no answer: no users
		}
		return func() {
			if !found {
				application.toast.Say("This use is in no declaration a server knows: an import, say")
			}
			done(around.Name, application.usersFound(locations, path, around))
		}
	})
	return true
}

// usersFound are the uses of a declaration, but its own name where it is declared.
func (application *Window) usersFound(locations []languageserver.Location, path string, declared languageserver.Symbol) []mode.Use {
	var users []mode.Use
	for _, location := range locations {
		if languageserver.PathOf(location.URI) == path && location.Range.Start.Line == declared.Selection.Start.Line {
			continue
		}
		if user, known := usesearch.ModeUseOf(application, location); known {
			users = append(users, user)
		}
	}
	return users
}
