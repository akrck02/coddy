package usesearch

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
)

// Advance asks each idle server about its next batch of places, starting servers as needed; it runs
// every frame, and a server that was reading is asked again once done.
func (uses *Uses) Advance() {
	search := uses.search
	if search == nil {
		return
	}
	if search.busy && search.Asked.Client.Ready() {
		uses.askAgain(search)
	}
	if len(search.pending) == 0 {
		return
	}
	var waiting []candidate
	batches, clients := map[string][]candidate{}, map[string]*languageserver.Client{}
	search.waitingFor = nil
	for _, place := range search.pending {
		client, key, reads := uses.servers.ClientFor(place.project, place.path)
		switch {
		case !reads:
			search.progress.unchecked++
		case client != nil && !client.Ready():
			waiting, search.waitingFor = append(waiting, place), client
		case client == nil || search.checking[key] || len(batches[key]) == usesBatch:
			waiting = append(waiting, place)
		default:
			batches[key], clients[key] = append(batches[key], place), client
		}
	}
	search.pending = waiting
	for key, batch := range batches {
		search.checking[key] = true
		uses.checkPlaces(search, key, clients[key], batch)
	}
	uses.note(search)
}

// checkPlaces asks a server in the background where the name at each place is declared; a place
// declared by the searched declaration is a use.
func (uses *Uses) checkPlaces(search *Search, key string, client *languageserver.Client, places []candidate) {
	uses.work.Run("uses "+key, func(stop context.Context) func() {
		answers := make([][]languageserver.Location, len(places))
		comments := commentReader{}
		for index, place := range places {
			if stop.Err() != nil {
				return nil
			}
			if !comments.mentionOnly(place) {
				answers[index] = askDeclaration(stop, client, place)
			}
		}
		return func() {
			if uses.search != search {
				return // a newer search
			}
			delete(search.checking, key)
			uses.keepChecked(search, places, answers)
		}
	})
}

// askDeclaration asks a server where the name at a place is declared, opening the file for it if needed.
func askDeclaration(stop context.Context, client *languageserver.Client, place candidate) []languageserver.Location {
	requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
	defer cancel()
	defer navigation.OpenFor(client, place.path)()
	asking, done := context.WithTimeout(requestContext, checkWait)
	defer done()
	locations, _ := client.Definition(asking, place.path, place.at) // a place the server cannot answer is no use
	return locations
}

// keepChecked keeps the places whose declaration is the one searched, and lists them.
func (uses *Uses) keepChecked(search *Search, places []candidate, answers [][]languageserver.Location) {
	declaration := languageserver.PathOf(search.declaration.URI)
	projects := uses.workspace.Projects
	for index, place := range places {
		search.progress.checked++
		delete(search.probable, placeKey(placeLocation(place, search.Name)))
		for _, answer := range answers[index] {
			mapped, fromLibrary := navigation.FromLibrary(uses.Libraries, projects, answer, search.Name)
			sameLine := mapped.Range.Start.Line == search.declaration.Range.Start.Line
			if languageserver.PathOf(mapped.URI) == declaration && (sameLine || fromLibrary) {
				use := placeLocation(place, search.Name)
				search.found[placeKey(use)] = use
				break
			}
		}
	}
	uses.show(search, false)
}

// askAgain asks the file's server again for the uses, now that it has read the projects.
func (uses *Uses) askAgain(search *Search) {
	search.busy = false
	asked, at := search.Asked, search.At
	uses.work.Run("references again", func(stop context.Context) func() {
		requestContext, cancel := context.WithTimeout(stop, navigation.RequestWait)
		defer cancel()
		locations, err := asked.Client.References(requestContext, asked.Path, at)
		return func() { uses.answeredAgain(search, locations, err) }
	})
}

// answeredAgain keeps the uses a server gave when asked again, or notes why it gave none.
func (uses *Uses) answeredAgain(search *Search, locations []languageserver.Location, err error) {
	if uses.search != search {
		return // a newer search
	}
	search.askedAgain = err
	for _, location := range locations {
		search.found[placeKey(location)] = location
	}
	uses.show(search, false)
}

// show shows the uses found so far and the search's note; opening tells it has just begun. Every
// change of the uses found, probable or checked shows them at once.
func (uses *Uses) show(search *Search, opening bool) {
	search.noted = search.note()
	uses.host.ShowUses(search, search.noted, opening)
}

// note says again how the search goes, when that changed, without laying the uses out again:
// the note changes with each word of a server's progress, the uses only where show is called.
func (uses *Uses) note(search *Search) {
	note := search.note()
	if note == search.noted {
		return
	}
	search.noted = note
	uses.host.NoteUses(note)
}
