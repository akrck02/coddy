package servers

import (
	"strings"
	"testing"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// shown are the words a build draws, once laid out.
func shown(test *testing.T, build func(context *ui.Context)) string {
	test.Helper()
	window, err := uitest.New(build, uitest.Size(900, 700))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	return strings.Join(window.Texts(), " | ")
}

// ownHome is a running server with a build tool's home of its own.
func ownHome(daemons, released int) fleet.View {
	return fleet.View{Client: &languageserver.Client{Server: languageserver.Server{Import: languageserver.Import{OwnHome: true}}},
		BuildTool: "Gradle", Daemons: daemons, Released: released, ReleasedAt: time.Date(2026, 11, 20, 15, 4, 0, 0, time.Local)}
}

func TestTheDaemonsLineSaysThoseRunningElseThoseReleasedElseNothing(test *testing.T) {
	panel := New(pane.Models{}, nil)
	cases := []struct {
		view fleet.View
		want string
	}{
		{ownHome(2, 1), "Gradle: 2 daemons of its own running, stopped once it is done; yours are left alone"},
		{ownHome(0, 1), "Gradle stopped once done: 1 daemon released at 15:04"},
		{ownHome(0, 0), ""},
	}
	for _, each := range cases {
		said := shown(test, func(context *ui.Context) { panel.buildDaemonsLine(context, each.view) })
		if each.want == "" && said != "" || !strings.Contains(said, each.want) {
			test.Errorf("%d running and %d released says %q, want %q", each.view.Daemons, each.view.Released, said, each.want)
		}
	}
	shared := ownHome(2, 0)
	shared.Client.Server.Import.OwnHome = false
	if said := shown(test, func(context *ui.Context) { panel.buildDaemonsLine(context, shared) }); said != "" {
		test.Errorf("a server on the person's own home speaks of their daemons: %q", said)
	}
}

func TestTheLogShowsTheLastLinesEachCutToItsWidth(test *testing.T) {
	panel := New(pane.Models{}, nil)
	var log []languageserver.Message
	for index := range serversLogLines + 1 {
		log = append(log, languageserver.Message{Text: strings.Repeat("x", index)})
	}
	log[len(log)-1].Text = strings.Repeat("y", serversLogWidth+5)
	said := shown(test, func(context *ui.Context) { panel.buildServerLog(context, log) })
	if strings.Contains(said, "  |") || !strings.Contains(said, "  x |") {
		test.Errorf("the log shows the oldest, empty message, or not the second: %q", said)
	}
	if !strings.Contains(said, strings.Repeat("y", serversLogWidth-1)+"…") || strings.Contains(said, strings.Repeat("y", serversLogWidth)) {
		test.Errorf("a long message is not cut to %d characters: %q", serversLogWidth, said)
	}
	exact := []languageserver.Message{{Text: strings.Repeat("z", serversLogWidth)}}
	if said := shown(test, func(context *ui.Context) { panel.buildServerLog(context, exact) }); !strings.Contains(said, strings.Repeat("z", serversLogWidth)) {
		test.Errorf("a message of exactly %d characters is cut: %q", serversLogWidth, said)
	}
}
