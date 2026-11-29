package usesearch

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/format/english"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
)

// Question is a search of uses as asked: the name, the place asked at, its file's server, and the name's project.
type Question struct {
	Name  string
	Home  int
	Asked navigation.Asking
	At    languageserver.Position
}

// Answer is what the file's server and git gave a question: the server's uses, the declaration,
// and each project's places holding the name, by folder.
type Answer struct {
	Locations, Declared []languageserver.Location
	Hits                map[string][]versioncontrol.Hit
	// Busy tells that the server was still reading the projects: it is asked again once done
	Busy bool
}

// Search is a list of uses being made: the file's server's, then places in other projects holding
// the name, each checked with its own server.
type Search struct {
	Question
	busy bool
	// askedAgain is why the server, asked again once it had read the projects, did not answer
	askedAgain error
	// declaration is where the name is declared, when known
	declaration languageserver.Location
	known       bool
	found       map[string]languageserver.Location // the uses, by path and line
	// probable are the places not checked yet whose file names the declaration for sure
	probable  map[string]languageserver.Location
	pending   []candidate
	checking  map[string]bool // the servers asked about some places now, by key
	checked   int
	total     int
	projects  map[string]bool // the projects the places are in
	left      int             // places past the limit, not checked
	unchecked int             // places no server reads
	noted     string          // the note shown last
	// shownUses are the counts shown last: found, probable and checked
	shownUses [3]int
	// waitingFor is a server still reading the projects: asked now it would answer nothing
	waitingFor *languageserver.Client
}

// Busy tells whether the file's server was still reading the projects, to be asked again once done.
func (search *Search) Busy() bool { return search.busy }

// Noted is the note shown last on how the search goes.
func (search *Search) Noted() string { return search.noted }

// shown tells which uses a search has: how many found, probable and checked.
func (search *Search) shown() [3]int {
	return [3]int{len(search.found), len(search.probable), search.checked}
}

// note says how the list of uses is still being made, or what it left out.
func (search *Search) note() string {
	asked := search.Asked.Client
	if !search.known {
		return "only " + asked.Server.Name + "'s: its declaration is not in a project open"
	}
	var words []string
	if search.busy {
		words = append(words, "more once "+fleet.StatusOf(asked.Server.Name, asked.Progress(), time.Now()))
	}
	if search.askedAgain != nil {
		words = append(words, asked.Server.Name+" could not be asked again, some may be missing: "+search.askedAgain.Error())
	}
	if waiting := search.waitingFor; waiting != nil && waiting != asked {
		words = append(words, "some wait for "+fleet.StatusOf(waiting.Server.Name, waiting.Progress(), time.Now()))
	}
	if search.checked < search.total-search.unchecked {
		words = append(words, fmt.Sprintf("checking %d of %d places in %s", search.checked, search.total-search.unchecked,
			english.Count(len(search.projects), "project")))
	}
	if probable := len(search.probable); probable > 0 {
		words = append(words, english.Count(probable, "probable use")+" not confirmed yet, marked ?")
	}
	if search.left > 0 {
		words = append(words, fmt.Sprintf("%d more places not checked", search.left))
	}
	if search.unchecked > 0 {
		words = append(words, fmt.Sprintf("%d in files no server reads", search.unchecked))
	}
	return strings.Join(words, " · ")
}

// placeKey names a place by its file, line and character.
func placeKey(location languageserver.Location) string {
	start := location.Range.Start
	return languageserver.PathOf(location.URI) + ":" + strconv.Itoa(start.Line) + ":" + strconv.Itoa(start.Character)
}
