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
	// declaration is where the name is declared, when a project open holds it; its URI is "" when
	// not, and then only the file's server's uses are listed
	declaration languageserver.Location
	found       map[string]languageserver.Location // the uses, by path and line
	// probable are the places not checked yet whose file names the declaration for sure
	probable map[string]languageserver.Location
	pending  []candidate
	checking map[string]bool // the servers asked about some places now, by key
	progress progress
	noted    string // the note shown last
	// waitingFor is a server still reading the projects: asked now it would answer nothing
	waitingFor *languageserver.Client
}

// Busy tells whether the file's server was still reading the projects, to be asked again once done.
func (search *Search) Busy() bool { return search.busy }

// Noted is the note shown last on how the search goes.
func (search *Search) Noted() string { return search.noted }

// note says how the list of uses is still being made, or what it left out.
func (search *Search) note() string {
	asked := search.Asked.Client
	if search.declaration.URI == "" {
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
	if checking := search.progress.checking(); checking != "" {
		words = append(words, checking)
	}
	if probable := len(search.probable); probable > 0 {
		words = append(words, english.Count(probable, "probable use")+" not confirmed yet, marked ?")
	}
	words = append(words, search.progress.leftOut()...)
	return strings.Join(words, " · ")
}

// progress is how far the check of the places other projects hold has gone.
type progress struct {
	// checked of total are the places their servers were asked about, of those kept to check
	checked, total int
	left           int // places past the limit, not checked
	unchecked      int // places in files no server reads
	projects       int // how many projects the places are in
}

// checking says how many places their servers have answered for so far, "" once all have.
func (progress progress) checking() string {
	readable := progress.total - progress.unchecked
	if progress.checked >= readable {
		return ""
	}
	return fmt.Sprintf("checking %d of %d places in %s", progress.checked, readable, english.Count(progress.projects, "project"))
}

// leftOut says which places are not checked at all: past the limit, or in files no server reads.
func (progress progress) leftOut() []string {
	var words []string
	if progress.left > 0 {
		words = append(words, fmt.Sprintf("%d more places not checked", progress.left))
	}
	if progress.unchecked > 0 {
		words = append(words, fmt.Sprintf("%d in files no server reads", progress.unchecked))
	}
	return words
}

// placeKey names a place by its file, line and character.
func placeKey(location languageserver.Location) string {
	start := location.Range.Start
	return languageserver.PathOf(location.URI) + ":" + strconv.Itoa(start.Line) + ":" + strconv.Itoa(start.Character)
}
