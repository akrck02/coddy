package usesearch

import (
	"context"
	"path/filepath"
	"sort"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// UsesAsked lists every use of the name at the caret, or clicked last: those the file's server
// knows, then those in other projects in sight, checked one by one.
func (navigator *Navigator) UsesAsked() {
	place, found := navigator.viewer.PlaceAsked()
	if !found {
		navigator.toast.Say("Click a name first, or place the caret on it")
		return
	}
	asked, ready := navigator.readyServer()
	if !ready {
		return
	}
	navigator.search(navigator.questionAt(place, asked))
}

// SearchUsesAgain makes the last search of uses again, from the start.
func (navigator *Navigator) SearchUsesAgain() {
	last := navigator.uses.Last()
	if last == nil {
		navigator.toast.Say("No search to make again: press ⌥F7 on a name")
		return
	}
	navigator.search(last.Question)
}

// search searches the uses of a name at a place of a file its server reads.
func (navigator *Navigator) search(question Question) {
	asked, at := question.Asked, question.At
	projects, options := navigator.inSightProjects(), navigator.wordSearch()
	navigator.WaitFor(asked.Client)
	navigator.work.Run("references", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		answer := Answer{Busy: !asked.Client.Ready()}
		locations, err := asked.Client.References(requestContext, asked.Path, at)
		answer.Locations = locations
		answer.Declared, _ = asked.Client.Definition(requestContext, asked.Path, at) // no declaration: only the server's uses are listed
		answer.Hits = Grep(stop, navigator.work, projects, question.Name, options)
		return func() {
			navigator.waiting = nil
			if err != nil {
				navigator.toast.Say("The uses could not be found: " + err.Error())
				return
			}
			navigator.uses.Begin(question, answer)
		}
	})
}

// inSightProjects are the projects in sight that are read.
func (navigator *Navigator) inSightProjects() []*project.Project {
	var projects []*project.Project
	for index, each := range navigator.workspace.Projects {
		if navigator.host.Searchable(index) {
			projects = append(projects, each)
		}
	}
	return projects
}

// wordSearch searches for a name as a whole word in the files a server of the table reads.
func (navigator *Navigator) wordSearch() versioncontrol.SearchOptions {
	options := versioncontrol.SearchOptions{WorkingTree: navigator.workspace.WorkingTree, Word: true}
	for _, known := range language.Languages {
		if known.ServerLanguage == "" || !navigator.servers.Reads(known.ServerLanguage) {
			continue
		}
		for _, extension := range known.Extensions {
			options.Files = append(options.Files, "*"+extension)
		}
	}
	sort.Strings(options.Files)
	return options
}

// UsersOf finds the declaration a use is in and who uses it, asking the file's own server. done
// gets the declaration's name and its uses; none when the use is in no declaration.
func (navigator *Navigator) UsersOf(use mode.Use, done func(declaration string, users []mode.Use)) bool {
	project := navigator.workspace.Projects[use.File.Project]
	path := filepath.Join(project.Path, filepath.FromSlash(use.File.Path))
	text := navigator.host.LineOf(path, use.Line-1)
	at := languageserver.Position{Line: use.Line - 1, Character: languageserver.UTF16Column(text, use.Start)}
	client, _, reads := navigator.servers.ClientFor(project.Path, path)
	switch {
	case !reads:
		navigator.toast.Say("No language server reads " + filepath.Base(path))
		return false
	case client == nil:
		navigator.toast.Say("The server of " + filepath.Base(path) + " is starting: try again in a moment")
		return false
	}
	navigator.work.Run("users of "+path, func(stop context.Context) func() {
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
				navigator.toast.Say("This use is in no declaration a server knows: an import, say")
			}
			done(around.Name, navigator.usersFound(locations, path, around))
		}
	})
	return true
}

// usersFound are the uses of a declaration, but its own name where it is declared.
func (navigator *Navigator) usersFound(locations []languageserver.Location, path string, declared languageserver.Symbol) []mode.Use {
	var users []mode.Use
	for _, location := range locations {
		if languageserver.PathOf(location.URI) == path && location.Range.Start.Line == declared.Selection.Start.Line {
			continue
		}
		if user, known := navigator.uses.ModeUseOf(location); known {
			users = append(users, user)
		}
	}
	return users
}
