package window

import (
	"context"
	"sort"

	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/trail"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// here is the spot the person is at: the file open and the line to come back to.
func (application *Window) here() (trail.Spot, bool) {
	view := &application.viewer
	if !view.IsOpen() || view.Project == nil {
		return trail.Spot{}, false
	}
	return trail.Spot{Path: view.Path(), Line: view.LineInSight()}, true
}

// readyServer is the running server of the file open, or says why there is none.
func (application *Window) readyServer() (navigation.Asking, bool) {
	asked, why := application.runningServer(true)
	if why != "" {
		application.toast.Say(why)
	}
	return asked, why == ""
}

// runningServer is readyServer silently; waking restarts a resting server, as a question does.
func (application *Window) runningServer(waking bool) (navigation.Asking, string) {
	open := application.viewer.ServedFile()
	client, version, why := application.servers.Asked(open, waking)
	if client == nil {
		return navigation.Asking{}, why
	}
	return navigation.Asking{Client: client, Path: open.Path, Text: open.Text(), Version: version}, ""
}

// positionOf is a place of the file open as the protocol counts it.
func (application *Window) positionOf(place viewer.Place) languageserver.Position {
	line := application.viewer.LineText(place.Line)
	return languageserver.Position{Line: place.Line, Character: languageserver.UTF16Column(line, place.Column)}
}

// GoToDefinition opens where the name at a place is declared, keeping the spot to go back to.
// Asked on the declaration itself, it searches the name's uses, as IntelliJ's ⌘B does.
func (application *Window) GoToDefinition(place viewer.Place) {
	asked, ready := application.readyServer()
	if !ready {
		return
	}
	at := application.positionOf(place)
	question := usesearch.Question{Name: navigation.WordAt(application.viewer.LineText(place.Line), place.Column),
		Home: application.viewer.Reference.Project, Asked: asked, At: at}
	from, _ := application.here()
	application.waitFor(asked.Client)
	application.work.Run("definition", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		locations, err := asked.Client.Definition(requestContext, asked.Path, at)
		return func() {
			application.waiting = nil
			switch {
			case err != nil:
				application.toast.Say("The declaration could not be found: " + err.Error())
			case len(locations) == 0:
				application.toast.Say("No declaration found")
			case navigation.Declares(locations[0], asked.Path, at):
				application.searchUses(question)
			default:
				location, _ := navigation.FromLibrary(application.settings.Libraries, application.workspace.Projects, locations[0], question.Name)
				application.goToLocation(from, location)
			}
		}
	})
}

// waitFor says, until the answer comes, that a question waits for a server still reading.
func (application *Window) waitFor(client *languageserver.Client) {
	application.waiting = nil
	if !client.Ready() {
		application.waiting = client
	}
}

// definitionAsked goes to the declaration of the name at the caret, or clicked last.
func (application *Window) definitionAsked() {
	place, found := application.viewer.PlaceAsked()
	if !found {
		application.toast.Say("⌘-click a name to go to its declaration")
		return
	}
	application.GoToDefinition(place)
}

// goToLocation opens a server's location when it is in a project open, keeping the spot left.
func (application *Window) goToLocation(from trail.Spot, location languageserver.Location) {
	path := languageserver.PathOf(location.URI)
	reference, found := workspace.ReferenceOf(application.workspace.Projects, path)
	if !found {
		application.toast.Say("Outside the projects open: " + navigation.OutsideName(application.settings.Libraries, location.URI, path))
		return
	}
	start := location.Range.Start
	column := languageserver.CharacterColumn(application.LineOf(path, start.Line), start.Character)
	application.leavingFor(reference, func() {
		application.trail.Leave(from)
		application.viewer.GoToColumn = column
		application.openFileAt(reference, start.Line+1)
	})
}

// stepTrail goes back (-1) or forward (1) on the trail, once unsaved edits are kept or dropped.
func (application *Window) stepTrail(step int) {
	target, found := application.trail.Next(step)
	if !found {
		return
	}
	reference, open := workspace.ReferenceOf(application.workspace.Projects, target.Path)
	if !open {
		application.trail.Drop(step) // its project was closed
		application.toast.Say("No longer open: " + target.Path)
		return
	}
	application.leavingFor(reference, func() {
		current, isOpen := application.here()
		application.trail.Take(step, current, isOpen)
		application.openFileAt(reference, target.Line)
	})
}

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

// Hover asks the server of the file open about the name the pointer rests on, and drops the card
// once the pointer leaves it. It says nothing when there is no server: resting is not asking.
func (application *Window) Hover(place viewer.Place, resting bool) {
	if !resting {
		application.work.Cancel("hover")
		application.hover = navigation.HoverCard{}
		return
	}
	asked, why := application.runningServer(false)
	if why != "" {
		return
	}
	at := application.positionOf(place)
	application.hover = navigation.HoverCard{Place: place, Resting: true, X: application.pointerX, Y: application.pointerY}
	application.work.Run("hover", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		text, err := asked.Client.Hover(requestContext, asked.Path, at)
		return func() {
			if err == nil && application.hover.Resting && application.hover.Place == place {
				application.hover.Text = text
			}
		}
	})
}
