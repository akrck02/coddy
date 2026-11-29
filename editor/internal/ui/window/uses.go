package window

import (
	"context"
	"sort"

	"github.com/akrck02/coddy/editor/internal/project"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// usesAsked lists every use of the name at the caret, or clicked last, in the finder's panel: those
// the file's server knows, then those in other projects in sight, checked one by one.
func (application *Window) usesAsked() {
	place, found := application.viewer.PlaceAsked()
	if !found {
		application.toast.Say("Click a name first, or place the caret on it")
		return
	}
	asked, ready := application.readyServer()
	if !ready {
		return
	}
	name := navigation.WordAt(application.viewer.LineText(place.Line), place.Column)
	application.searchUses(usesearch.Question{Name: name, Home: application.viewer.Reference.Project,
		Asked: asked, At: application.positionOf(place)})
}

// searchUses searches the uses of a name at a place of a file its server reads.
func (application *Window) searchUses(question usesearch.Question) {
	asked, at := question.Asked, question.At
	projects, options := application.inSightProjects(), application.wordSearch()
	application.waitFor(asked.Client)
	application.work.Run("references", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		answer := usesearch.Answer{Busy: !asked.Client.Ready()}
		locations, err := asked.Client.References(requestContext, asked.Path, at)
		answer.Locations = locations
		answer.Declared, _ = asked.Client.Definition(requestContext, asked.Path, at) // no declaration: only the server's uses are listed
		answer.Hits = usesearch.Grep(stop, application.work, projects, question.Name, options)
		return func() {
			application.waiting = nil
			if err != nil {
				application.toast.Say("The uses could not be found: " + err.Error())
				return
			}
			application.uses.Begin(question, answer)
		}
	})
}

// inSightProjects are the projects in sight that are read.
func (application *Window) inSightProjects() []*project.Project {
	var projects []*project.Project
	for index, project := range application.workspace.Projects {
		if application.Searchable(index) {
			projects = append(projects, project)
		}
	}
	return projects
}

// wordSearch searches for a name as a whole word in the files a server of the table reads.
func (application *Window) wordSearch() versioncontrol.SearchOptions {
	options := versioncontrol.SearchOptions{WorkingTree: application.workspace.WorkingTree, Word: true}
	for _, known := range language.Languages {
		if known.ServerLanguage == "" || !application.servers.Reads(known.ServerLanguage) {
			continue
		}
		for _, extension := range known.Extensions {
			options.Files = append(options.Files, "*"+extension)
		}
	}
	sort.Strings(options.Files)
	return options
}
