package window

import (
	"context"
	"path/filepath"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
)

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
		application.toast = "No language server reads " + filepath.Base(path)
		return false
	case client == nil:
		application.toast = "The server of " + filepath.Base(path) + " is starting: try again in a moment"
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
				application.toast = "This use is in no declaration a server knows: an import, say"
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
		if user, known := navigation.ModeUseOf(application, location); known {
			users = append(users, user)
		}
	}
	return users
}
