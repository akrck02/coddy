package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/trail"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/usesearch"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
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
	open := application.servedFile()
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
