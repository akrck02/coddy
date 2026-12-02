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

// SearchUsesAgain makes the last search of uses again, from the start.
func (uses *Uses) SearchUsesAgain() {
	last := uses.Last()
	if last == nil {
		uses.toast.Say("No search to make again: press ⌥F7 on a name")
		return
	}
	uses.FindUses(last.Question)
}

// FindUses searches the uses of a name at a place of a file its server reads: those the server
// knows, then those in other projects in sight, checked one by one.
func (uses *Uses) FindUses(question navigation.Question) {
	asked, at := question.Asked, question.At
	projects, options := uses.inSightProjects(), uses.wordSearch()
	uses.waiting.For(asked.Client)
	uses.work.Run("references", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		answer := Answer{Busy: !asked.Client.Ready()}
		locations, err := asked.Client.References(requestContext, asked.Path, at)
		answer.Locations = locations
		answer.Declared, _ = asked.Client.Definition(requestContext, asked.Path, at) // no declaration: only the server's uses are listed
		answer.Hits = Grep(stop, uses.work, projects, question.Name, options)
		return func() {
			uses.waiting.Done()
			if err != nil {
				uses.toast.Say("The uses could not be found: " + err.Error())
				return
			}
			uses.Begin(question, answer)
		}
	})
}

// inSightProjects are the projects in sight that are read.
func (uses *Uses) inSightProjects() []*project.Project {
	var projects []*project.Project
	for index, each := range uses.workspace.Projects {
		if uses.projects.Searchable(index) {
			projects = append(projects, each)
		}
	}
	return projects
}

// wordSearch searches for a name as a whole word in the files a server of the table reads.
func (uses *Uses) wordSearch() versioncontrol.SearchOptions {
	options := versioncontrol.SearchOptions{WorkingTree: uses.workspace.WorkingTree, Word: true}
	for _, known := range language.Languages {
		if known.ServerLanguage == "" || !uses.servers.Reads(known.ServerLanguage) {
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
func (uses *Uses) UsersOf(use mode.Use, done func(declaration string, users []mode.Use)) bool {
	project := uses.workspace.Projects[use.File.Project]
	path := filepath.Join(project.Path, filepath.FromSlash(use.File.Path))
	text := navigation.LineOf(uses.viewer, path, use.Line-1)
	at := languageserver.Position{Line: use.Line - 1, Character: languageserver.UTF16Column(text, use.Start)}
	client, _, reads := uses.servers.ClientFor(project.Path, path)
	switch {
	case !reads:
		uses.toast.Say("No language server reads " + filepath.Base(path))
		return false
	case client == nil:
		uses.toast.Say("The server of " + filepath.Base(path) + " is starting: try again in a moment")
		return false
	}
	uses.work.Run("users of "+path, func(stop context.Context) func() {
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
				uses.toast.Say("This use is in no declaration a server knows: an import, say")
			}
			done(around.Name, uses.usersFound(locations, path, around))
		}
	})
	return true
}

// usersFound are the uses of a declaration, but its own name where it is declared.
func (uses *Uses) usersFound(locations []languageserver.Location, path string, declared languageserver.Symbol) []mode.Use {
	var users []mode.Use
	for _, location := range locations {
		if languageserver.PathOf(location.URI) == path && location.Range.Start.Line == declared.Selection.Start.Line {
			continue
		}
		if user, known := uses.ModeUseOf(location); known {
			users = append(users, user)
		}
	}
	return users
}
