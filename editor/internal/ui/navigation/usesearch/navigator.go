package usesearch

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/navigation/trail"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// Navigator follows the names of the file open: to their declaration, back and forth on the trail
// of places left, to a card of what the server says of them, and to their uses.
type Navigator struct {
	host      Host
	viewer    *viewer.Viewer
	servers   *fleet.Fleet
	workspace *workspace.Workspace
	work      *work.Queue
	toast     *pane.Toast
	uses      *Uses
	trail     trail.Trail
	// waiting is the server a question waits for, still reading the projects, to say so
	waiting *languageserver.Client
	// card is what the server says of the name the pointer rests on, at the pointer
	card               navigation.HoverCard
	pointerX, pointerY float32
}

// NewNavigator follows the names of the file a viewer has open, asking the servers given, and
// searches their uses with uses.
func NewNavigator(host Host, models pane.Models, view *viewer.Viewer, servers *fleet.Fleet, uses *Uses) *Navigator {
	return &Navigator{host: host, viewer: view, servers: servers, workspace: models.Workspace, work: models.Work,
		toast: models.Toast, uses: uses}
}

// Waiting is the server a question waits for while it reads the projects; nil when none does.
func (navigator *Navigator) Waiting() *languageserver.Client {
	if navigator.waiting == nil || navigator.waiting.Ready() {
		return nil
	}
	return navigator.waiting
}

// Card is what the server says of the name the pointer rests on; its Text is "" until it answers.
func (navigator *Navigator) Card() navigation.HoverCard { return navigator.card }

// PointAt keeps where the pointer is, for a card to show there.
func (navigator *Navigator) PointAt(x, y float32) { navigator.pointerX, navigator.pointerY = x, y }

// here is the spot the person is at: the file open and the line to come back to.
func (navigator *Navigator) here() (trail.Spot, bool) {
	view := navigator.viewer
	if !view.IsOpen() || view.Project == nil {
		return trail.Spot{}, false
	}
	return trail.Spot{Path: view.Path(), Line: view.LineInSight()}, true
}

// readyServer is the running server of the file open, or says why there is none.
func (navigator *Navigator) readyServer() (navigation.Asking, bool) {
	asked, why := navigator.runningServer(true)
	if why != "" {
		navigator.toast.Say(why)
	}
	return asked, why == ""
}

// runningServer is readyServer silently; waking restarts a resting server, as a question does.
func (navigator *Navigator) runningServer(waking bool) (navigation.Asking, string) {
	open := navigator.viewer.ServedFile()
	client, version, why := navigator.servers.Asked(open, waking)
	if client == nil {
		return navigation.Asking{}, why
	}
	return navigation.Asking{Client: client, Path: open.Path, Text: open.Text(), Version: version}, ""
}

// positionOf is a place of the file open as the protocol counts it.
func (navigator *Navigator) positionOf(place viewer.Place) languageserver.Position {
	line := navigator.viewer.LineText(place.Line)
	return languageserver.Position{Line: place.Line, Character: languageserver.UTF16Column(line, place.Column)}
}

// questionAt is the question of the name at a place of the file open, to a server.
func (navigator *Navigator) questionAt(place viewer.Place, asked navigation.Asking) Question {
	return Question{Name: navigation.WordAt(navigator.viewer.LineText(place.Line), place.Column),
		Home: navigator.viewer.Reference.Project, Asked: asked, At: navigator.positionOf(place)}
}

// WaitFor says, until the answer comes, that a question waits for a server still reading.
func (navigator *Navigator) WaitFor(client *languageserver.Client) {
	navigator.waiting = nil
	if !client.Ready() {
		navigator.waiting = client
	}
}

// GoToDefinition opens where the name at a place is declared, keeping the spot to go back to.
// Asked on the declaration itself, it searches the name's uses, as IntelliJ's ⌘B does.
func (navigator *Navigator) GoToDefinition(place viewer.Place) {
	asked, ready := navigator.readyServer()
	if !ready {
		return
	}
	question := navigator.questionAt(place, asked)
	from, _ := navigator.here()
	navigator.WaitFor(asked.Client)
	navigator.work.Run("definition", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		locations, err := asked.Client.Definition(requestContext, asked.Path, question.At)
		return func() {
			navigator.waiting = nil
			switch {
			case err != nil:
				navigator.toast.Say("The declaration could not be found: " + err.Error())
			case len(locations) == 0:
				navigator.toast.Say("No declaration found")
			case navigation.Declares(locations[0], asked.Path, question.At):
				navigator.search(question)
			default:
				location, _ := navigation.FromLibrary(navigator.uses.Libraries, navigator.workspace.Projects, locations[0], question.Name)
				navigator.goToLocation(from, location)
			}
		}
	})
}

// DefinitionAsked goes to the declaration of the name at the caret, or clicked last.
func (navigator *Navigator) DefinitionAsked() {
	place, found := navigator.viewer.PlaceAsked()
	if !found {
		navigator.toast.Say("⌘-click a name to go to its declaration")
		return
	}
	navigator.GoToDefinition(place)
}

// goToLocation opens a server's location when it is in a project open, keeping the spot left.
func (navigator *Navigator) goToLocation(from trail.Spot, location languageserver.Location) {
	path := languageserver.PathOf(location.URI)
	reference, found := workspace.ReferenceOf(navigator.workspace.Projects, path)
	if !found {
		navigator.toast.Say("Outside the projects open: " + navigation.OutsideName(navigator.uses.Libraries, location.URI, path))
		return
	}
	start := location.Range.Start
	column := languageserver.CharacterColumn(navigator.host.LineOf(path, start.Line), start.Character)
	navigator.host.LeaveFor(reference, func() {
		navigator.trail.Leave(from)
		navigator.viewer.GoToColumn = column
		navigator.host.OpenFileAt(reference, start.Line+1)
	})
}

// StepTrail goes back (-1) or forward (1) on the trail, once unsaved edits are kept or dropped.
func (navigator *Navigator) StepTrail(step int) {
	target, found := navigator.trail.Next(step)
	if !found {
		return
	}
	reference, open := workspace.ReferenceOf(navigator.workspace.Projects, target.Path)
	if !open {
		navigator.trail.Drop(step) // its project was closed
		navigator.toast.Say("No longer open: " + target.Path)
		return
	}
	navigator.host.LeaveFor(reference, func() {
		current, isOpen := navigator.here()
		navigator.trail.Take(step, current, isOpen)
		navigator.host.OpenFileAt(reference, target.Line)
	})
}

// Hover asks the server of the file open about the name the pointer rests on, and drops the card
// once the pointer leaves it. It says nothing when there is no server: resting is not asking.
func (navigator *Navigator) Hover(place viewer.Place, resting bool) {
	if !resting {
		navigator.work.Cancel("hover")
		navigator.card = navigation.HoverCard{}
		return
	}
	asked, why := navigator.runningServer(false)
	if why != "" {
		return
	}
	at := navigator.positionOf(place)
	navigator.card = navigation.HoverCard{Place: place, Resting: true, X: navigator.pointerX, Y: navigator.pointerY}
	navigator.work.Run("hover", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		asked.TellFirst()
		text, err := asked.Client.Hover(requestContext, asked.Path, at)
		return func() {
			if err == nil && navigator.card.Resting && navigator.card.Place == place {
				navigator.card.Text = text
			}
		}
	})
}
