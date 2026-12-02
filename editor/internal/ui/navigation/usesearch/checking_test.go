package usesearch

import (
	"strings"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/navigation"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/coddy/sdk/jsonrpc"
)

// shownHost is a window that counts how often the uses are laid out, and keeps the last note.
type shownHost struct {
	shown int
	noted string
}

func (host *shownHost) ShowUses(search *Search, note string, opening bool) {
	host.shown++
	host.noted = note
}
func (host *shownHost) NoteUses(note string) { host.noted = note }

// everyProject is projects all in sight and searched, with no changed files to step through.
type everyProject struct{}

func (everyProject) Hidden(*project.Project) bool            { return false }
func (everyProject) ShowEveryProject()                       {}
func (everyProject) Shows(workspace.FileReference) bool      { return true }
func (everyProject) Searchable(int) bool                     { return true }
func (everyProject) ChangedFiles() []workspace.FileReference { return nil }
func (everyProject) Relist()                                 {}

func TestANewNoteAloneDoesNotLayTheUsesOutAgain(test *testing.T) {
	host := &shownHost{}
	space := workspace.New("", false)
	uses := NewUses(host, pane.Models{Workspace: &space, Projects: everyProject{}}, fleet.New(fleet.Settings{}, fleet.Models{Workspace: &space}, nil, nil), nil, &navigation.Waiting{})
	search := &Search{declaration: languageserver.Location{URI: "file:///lighthouse/lamp.go"}, found: map[string]languageserver.Location{}}
	uses.search = search
	uses.show(search, true)
	search.progress.unchecked++ // the note says one more place no server reads; the uses are the same
	uses.note(search)
	if host.shown != 1 {
		test.Errorf("a new note laid the uses out %d times more", host.shown-1)
	}
	if !strings.Contains(host.noted, "in files no server reads") {
		test.Errorf("the note shown is %q", host.noted)
	}
}

func TestAServerThatFailsWhenAskedAgainIsToldInTheNote(test *testing.T) {
	host := &shownHost{}
	space := workspace.New("", false)
	uses := NewUses(host, pane.Models{Workspace: &space, Projects: everyProject{}}, fleet.New(fleet.Settings{}, fleet.Models{Workspace: &space}, nil, nil), nil, &navigation.Waiting{})
	search := &Search{declaration: languageserver.Location{URI: "file:///lighthouse/lamp.go"}, found: map[string]languageserver.Location{"somewhere:9": {}}}
	search.Asked.Client = &languageserver.Client{Server: languageserver.Server{Name: "gopls"}}
	uses.search = search
	uses.answeredAgain(search, nil, jsonrpc.RequestFailed)
	if !strings.Contains(host.noted, "gopls could not be asked again") {
		test.Errorf("the note after a failed second ask is %q", host.noted)
	}
	if len(search.found) != 1 {
		test.Errorf("the uses found before were lost: %d left", len(search.found))
	}
}

// The note alone is said again cheaply, so a use a server confirms must lay the uses out itself.
func TestAUseConfirmedIsLaidOutAtOnce(test *testing.T) {
	host := &shownHost{}
	space := workspace.New("", false)
	uses := NewUses(host, pane.Models{Workspace: &space, Projects: everyProject{}}, fleet.New(fleet.Settings{}, fleet.Models{Workspace: &space}, nil, nil), nil, &navigation.Waiting{})
	declared := languageserver.Location{URI: "file:///lighthouse/lamp.go"}
	search := &Search{Question: navigation.Question{Name: "Lamp"}, declaration: declared, found: map[string]languageserver.Location{}}
	uses.search = search
	place := candidate{path: "/harbour/quay.go", project: "/harbour", at: languageserver.Position{Line: 3, Character: 8}}
	uses.keepChecked(search, []candidate{place}, [][]languageserver.Location{{declared}})
	if len(search.found) != 1 || host.shown != 1 {
		test.Errorf("a confirmed use left %d found and laid the uses out %d times, want 1 and 1", len(search.found), host.shown)
	}
}
