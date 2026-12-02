package servers

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/format/english"
	"github.com/akrck02/coddy/editor/internal/language"
	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/ui/linewrap"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

const (
	serversPanelWidth = 760
	// serversRoomAround is the window's height the panel leaves to its title, button and margins
	serversRoomAround = 180
	// serversLogLines is how many of a server's last messages the panel shows
	serversLogLines = 12
	// serversLogWidth is how many characters of a message the panel shows, on one line
	serversLogWidth = 100
)

// BuildPanel is the servers panel: for each language server, what it does, each project it
// reads with how far it is and how long it took, and its last messages.
func (panel *Panel) BuildPanel(context *ui.Context) {
	if !panel.open {
		return
	}
	panel.fleet.Measure(time.Now())
	dismissed := context.Sheet("Language servers", ui.SheetOptions{Width: ui.Fixed(serversPanelWidth)}, func() {
		_, windowHeight := context.Size()
		context.ScrollArea("servers", ui.Layout{Width: ui.Grow(), Height: ui.Fixed(max(windowHeight-serversRoomAround, 200))}, func() {
			context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Gap: 12}, func() {
				panel.buildServerList(context)
			})
		})
		context.Row(func() {
			context.Spacer()
			if context.PrimaryButton("Close") {
				panel.open = false
			}
		})
	})
	if dismissed {
		panel.open = false
	}
}

// buildServerList shows a card for every server the window knows of, whatever its state.
func (panel *Panel) buildServerList(context *ui.Context) {
	views := panel.fleet.Views()
	for _, view := range views {
		panel.buildServerCard(context, view)
	}
	if len(views) == 0 {
		context.Caption("No language server runs: one starts when a file of its language is opened.")
	}
}

// languageOf is the language a server reads, as people call it ("Java" for jdtls); its own name
// for one the window does not know.
func (panel *Panel) languageOf(name string) string {
	if server, found := panel.fleet.Named(name); found && len(server.Languages) > 0 {
		return language.NameOfServerLanguage(server.Languages[0])
	}
	return name
}

// buildServerCard is one server: its state, a few words of what it does and how far it is, and
// on asking, its projects and its last messages.
func (panel *Panel) buildServerCard(context *ui.Context, view fleet.View) {
	palette := context.Theme
	card := ui.Look{Fill: palette.Sunken, Radius: 8}
	context.Frame(ui.Layout{Direction: ui.Vertical, Width: ui.Grow(), Padding: ui.Pad(14), Gap: 8}, card, func() {
		panel.buildCardHead(context, view)
		if view.State == fleet.Working && view.Fraction >= 0 { // a bar of a length nobody knows would say 0 %
			panel.buildBar(context, view.Fraction, dotColour(palette, view.State))
		}
		quiet := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft}
		if view.Client == nil {
			measure := func(text string) float32 { return context.TextWidth(text, quiet) }
			for _, line := range linewrap.Lines([]string{view.Why}, serversPanelWidth-60, measure) {
				context.Text(line, quiet)
			}
			return
		}
		context.Text(panel.cardFacts(view), quiet)
		panel.buildDaemonsLine(context, view)
		buildModelsLine(context, view)
		buildLeftOut(context, view.LeftOut)
		if activity := strings.TrimSpace(view.Progress.Detail); activity != "" && view.State != fleet.Ready {
			if fitted := context.Elide(activity, quiet, serversPanelWidth-80); fitted != "" {
				context.Text(fitted, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet})
			}
		}
		panel.buildCardDetails(context, view)
	})
}

// buildCardHead is a card's first line: the state's dot, the name, the few words, the time it has
// worked, and the button that stops a running server.
func (panel *Panel) buildCardHead(context *ui.Context, view fleet.View) {
	palette := context.Theme
	context.Box(ui.Layout{Width: ui.Grow(), Gap: 10, AlignY: ui.Center}, func() {
		buildDot(context, view.State, 10)
		context.Text(panel.languageOf(view.Name), ui.TextStyle{Weight: draw2d.Bold})
		context.Text(view.Name, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet, Weight: draw2d.Mono})
		context.Text(view.Headline, ui.TextStyle{Color: palette.InkSoft})
		context.Spacer()
		if elapsed := view.Elapsed(time.Now()); elapsed != "" {
			if last := lastTime(view); last != "" {
				elapsed += " · " + last
			}
			context.Text(elapsed, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkQuiet, Weight: draw2d.Mono})
		}
		if view.Installable && context.PrimaryButton("Install##"+view.Name) {
			panel.fleet.Install(view.Name)
		}
		if view.Client != nil && context.Button("Stop##"+view.Key) {
			panel.fleet.Pause(view.Key, view.Client) // the next question starts it again
		}
	})
}

// cardFacts are a running server's facts in a line: its projects, what it takes, when it started.
func (panel *Panel) cardFacts(view fleet.View) string {
	facts := english.Count(len(view.Progress.Projects), "project")
	if view.Usage != "" {
		facts += " · " + view.Usage
	}
	return facts + " · since " + view.Progress.Started.Format("15:04")
}

// buildCardDetails is the link that shows a server's projects and its last messages, and them.
func (panel *Panel) buildCardDetails(context *ui.Context, view fleet.View) {
	if panel.details == nil {
		panel.details = map[string]bool{}
	}
	open := panel.details[view.Name]
	label, icon := "Show details", "chevron-right"
	if open {
		label, icon = "Hide details", "chevron-down"
	}
	palette := context.Theme
	if context.Clickable("details "+view.Name, ui.Layout{Padding: ui.PadXY(4, 2), Gap: 4, AlignY: ui.Center}, panel.hoverLooks(), func() {
		context.IconSized(icon, 12, palette.Primary)
		context.Text(label, ui.TextStyle{Size: palette.SmallTextSize, Color: palette.Primary})
	}) {
		panel.details[view.Name] = !open
	}
	if open {
		panel.buildServerProjects(context, view.Progress.Projects)
		panel.buildServerLog(context, view.Progress.Log)
	}
}

// buildServerProjects lists the projects a server reads, with how far it is with each.
func (panel *Panel) buildServerProjects(context *ui.Context, projects []languageserver.ProjectProgress) {
	palette := context.Theme
	small := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft}
	for _, project := range projects {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 12}, func() {
			context.Box(ui.Layout{Width: ui.Grow()}, func() { context.Text(filepath.Base(project.Path), small) })
			context.Box(ui.Layout{Width: ui.Fixed(80)}, func() { context.Text(project.State, small) })
			took := ""
			if project.Took > 0 {
				took = fleet.Clock(project.Took)
			}
			context.Box(ui.Layout{Width: ui.Fixed(44)}, func() { context.Text(took, small) })
		})
	}
}

// buildServerLog shows a server's last messages, errors in the warning colour.
func (panel *Panel) buildServerLog(context *ui.Context, log []languageserver.Message) {
	if len(log) == 0 {
		return
	}
	palette := context.Theme
	context.Text("Last messages", ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Bold, Color: palette.InkSoft})
	for _, message := range log[max(len(log)-serversLogLines, 0):] {
		style := ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Mono, Color: palette.InkSoft}
		if message.Error {
			style.Color = palette.Warning
		}
		text := []rune(message.Text)
		if len(text) > serversLogWidth {
			text = append(text[:serversLogWidth-1], '…')
		}
		context.Text(message.At.Format("15:04:05")+"  "+string(text), style)
	}
}

// buildDaemonsLine says what a server with a build tool's home of its own does with the tool: its
// daemons running, or those the reader stopped once it was done importing.
func (panel *Panel) buildDaemonsLine(context *ui.Context, view fleet.View) {
	if !view.Client.Server.Import.OwnHome {
		return
	}
	tool := view.BuildTool
	subject := tool
	if tool == "" {
		subject = "Its build tool"
	}
	palette := context.Theme
	running, released, at := view.Daemons, view.Released, view.ReleasedAt
	switch {
	case running > 0:
		buildIconLine(context, "cog", palette.InkSoft,
			fmt.Sprintf("%s: %s of its own running, stopped once it is done; yours are left alone", subject, english.Count(running, "daemon")))
	case released > 0:
		buildIconLine(context, "check", palette.Positive,
			fmt.Sprintf("%s stopped once done: %s released at %s", subject, english.Count(released, "daemon"), at.Format("15:04")))
	}
}

// buildModelsLine says, for a server given the models of its projects, how it read them: from
// their models, or imported with its build tool and their models kept.
func buildModelsLine(context *ui.Context, view fleet.View) {
	if view.Client.Server.Import.Models == nil {
		return
	}
	read := view.Models
	words, trouble := modelWords(view.BuildTool, read.FromModel, read.Imported, read.KeptAt, read.Why)
	if words == "" {
		return
	}
	palette := context.Theme
	icon, colour := "check", palette.Positive
	if trouble {
		icon, colour = "triangle-alert", palette.Warning
	}
	buildIconLine(context, icon, colour, words)
}

// buildIconLine is a line of small words after a small icon in a colour.
func buildIconLine(context *ui.Context, icon string, colour draw2d.Color, words string) {
	context.Box(ui.Layout{Gap: 6, AlignY: ui.Center}, func() {
		context.IconSized(icon, 12, colour)
		context.Text(words, ui.TextStyle{Size: context.Theme.SmallTextSize, Color: context.Theme.InkSoft})
	})
}

// hoverLooks are how a clickable line of the servers' views shows under the pointer and pressed.
func (panel *Panel) hoverLooks() ui.Looks {
	hovered := ui.Look{Fill: panel.models.Appearance.Look().Hover, Radius: 4}
	return ui.Looks{Hovered: hovered, Pressed: hovered}
}

// modelWords say how a server read its projects with a build tool, and whether their models could
// not be kept: "16 projects from their models · 3 imported with Gradle, models kept at 15:04". An
// empty tool is not named: "3 imported".
func modelWords(tool string, fromModel, imported int, keptAt time.Time, why string) (string, bool) {
	var parts []string
	if fromModel > 0 {
		parts = append(parts, english.Count(fromModel, "project")+" from their models"+naming(", no ", tool))
	}
	importedWith := english.Count(imported, "project") + " imported" + naming(" with ", tool)
	switch {
	case imported == 0:
	case why != "":
		parts = append(parts, importedWith+"; their models could not be kept: "+why)
	case keptAt.IsZero():
		parts = append(parts, importedWith+"; their models are kept once it is done")
	default:
		parts = append(parts, importedWith+", models kept at "+keptAt.Format("15:04"))
	}
	return strings.Join(parts, " · "), why != ""
}

// naming is the words that name a build tool, the tool after before; "" when there is no tool to name.
func naming(before, tool string) string {
	if tool == "" {
		return ""
	}
	return before + tool
}

// buildLeftOut lists the projects a server leaves out, each with why: their uses are found by
// their text only.
func buildLeftOut(context *ui.Context, left []fleet.LeftOutProject) {
	if len(left) == 0 {
		return
	}
	palette := context.Theme
	context.Frame(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(1)}, ui.Look{Fill: palette.Line}, nil)
	context.Box(ui.Layout{Gap: 6, AlignY: ui.Center}, func() {
		context.IconSized("zap-off", 12, palette.Warning)
		context.Text(fmt.Sprintf("Left out of this server (%d): text only", len(left)), ui.TextStyle{Size: palette.SmallTextSize, Weight: draw2d.Medium, Color: palette.Warning})
	})
	small := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft}
	measure := func(text string) float32 { return context.TextWidth(text, small) }
	for _, project := range left {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 12}, func() {
			context.Box(ui.Layout{Width: ui.Fixed(200)}, func() { context.Text(project.Name, ui.TextStyle{Size: palette.SmallTextSize}) })
			context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Grow()}, func() {
				for _, line := range linewrap.Lines([]string{english.Capitalised(project.Why) + "."}, serversPanelWidth-290, measure) {
					context.Text(line, small)
				}
			})
		})
	}
}

// dotColour is the colour of a server's state: green when ready, the accent while it works, quiet
// while it starts or rests, the warning's when it cannot run.
func dotColour(palette ui.Theme, state fleet.State) draw2d.Color {
	switch state {
	case fleet.Ready:
		return palette.Positive
	case fleet.Working:
		return palette.Primary
	case fleet.Broken:
		return palette.Warning
	}
	return palette.InkQuiet
}

// buildDot is a server's state as a small round mark.
func buildDot(context *ui.Context, state fleet.State, size float32) {
	colour := dotColour(context.Theme, state)
	context.Paint(ui.Layout{Width: ui.Fixed(size), Height: ui.Fixed(size)}, func(area draw2d.Rectangle, drawing *draw2d.List) {
		if state == fleet.Resting {
			drawing.Rectangle(area, size/2, draw2d.Color{}, colour, 1.5)
			return
		}
		drawing.Rectangle(area, size/2, colour, draw2d.Color{}, 0)
	})
}

// buildBar is how far a server is, as a thin bar across its card.
func (panel *Panel) buildBar(context *ui.Context, fraction float32, colour draw2d.Color) {
	track := panel.models.Appearance.Look().Hover.Mix(context.Theme.Ink, 0.12)
	context.Paint(ui.Layout{Width: ui.Grow(), Height: ui.Fixed(4)}, func(area draw2d.Rectangle, drawing *draw2d.List) {
		drawing.Rectangle(area, 2, track, draw2d.Color{}, 0)
		if fraction > 0 {
			done := area
			done.Width = area.Width * min(fraction, 1)
			drawing.Rectangle(done, 2, colour, draw2d.Color{}, 0)
		}
	})
}
