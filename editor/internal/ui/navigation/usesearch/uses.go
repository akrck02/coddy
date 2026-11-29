package usesearch

import (
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

const (
	// usesCheckLimit is how many places of other files are checked at most, the nearest first
	usesCheckLimit = 300
	// usesBatch is how many places one job asks a server about, so the list grows as it goes
	usesBatch = 20
	// checkWait is how long one place's question may take; it is asked only once its server has read the projects
	checkWait = 30 * time.Second
)

// Uses searches the uses of names across the projects open, one search at a time.
type Uses struct {
	// Libraries finds the source of what a library declares; nil leaves places in libraries.
	Libraries navigation.Libraries
	// Mentions finds the probable uses before their servers answer; nil shows none.
	Mentions Mentions
	host     Host
	// servers are the language servers each place is checked with
	servers *fleet.Fleet
	// workspace holds the projects open, and work is the queue the checks run on
	workspace *workspace.Workspace
	work      *work.Queue
	search    *Search
}

// NewUses is a searcher of uses that shows them in a window, across the projects of its models'
// workspace, checking each place with the servers given and running its jobs on the models' queue.
func NewUses(host Host, models pane.Models, servers *fleet.Fleet) Uses {
	return Uses{host: host, servers: servers, workspace: models.Workspace, work: models.Work}
}

// Last is the last search made, nil before the first.
func (uses *Uses) Last() *Search { return uses.search }

// Begin lists the uses the file's server gave, and checks the other places once the declaration is known.
func (uses *Uses) Begin(question Question, answer Answer) {
	search := &Search{Question: question, busy: answer.Busy}
	search.found, search.checking = map[string]languageserver.Location{}, map[string]bool{}
	for _, location := range answer.Locations {
		search.found[placeKey(location)] = location
	}
	if len(answer.Declared) > 0 {
		projects := uses.workspace.Projects
		declaration, _ := navigation.FromLibrary(uses.Libraries, projects, answer.Declared[0], search.Name)
		if _, inProject := workspace.ReferenceOf(projects, languageserver.PathOf(declaration.URI)); inProject {
			search.declaration = declaration
		}
	}
	if search.declaration.URI != "" {
		uses.addCandidates(search, answer.Hits)
	}
	uses.search = search
	uses.show(search, true)
	uses.Advance()
}
