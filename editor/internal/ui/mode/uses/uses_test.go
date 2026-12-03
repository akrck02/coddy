package uses

import (
	"strconv"
	"testing"

	"github.com/akrck02/coddy/editor/internal/action"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/builds"
	"github.com/akrck02/coddy/editor/internal/ui/frame"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/shortcut"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/theme"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
)

// window is a window of projects for the mode to work in, noting what it is asked.
type window struct {
	models   pane.Models
	revealed []mode.Use
}

func (fake *window) Reveal(workspace.FileReference) {}
func (fake *window) Target() (workspace.FileReference, bool, bool) {
	return workspace.FileReference{}, false, false
}
func (fake *window) OwnBinding(id string) shortcut.Binding {
	return shortcut.Binding{Action: action.Action{ID: id, Description: id}}
}
func (fake *window) RevealLine(file workspace.FileReference, line int) {
	fake.revealed = append(fake.revealed, mode.Use{File: file, Line: line})
}

func (fake *window) SearchUsesAgain() {}

// everyProject is projects all in sight and searched, with no changed files to step through.
type everyProject struct{}

func (everyProject) Hidden(*project.Project) bool            { return false }
func (everyProject) ShowEveryProject()                       {}
func (everyProject) Shows(workspace.FileReference) bool      { return true }
func (everyProject) Searchable(int) bool                     { return true }
func (everyProject) ChangedFiles() []workspace.FileReference { return nil }
func (everyProject) Relist()                                 {}

// UsersOf says the Keeper class is used by quay's Dock, twice, and lighthouse's Lens.
func (fake *window) UsersOf(use mode.Use, done func(string, []mode.Use)) bool {
	done("Keeper", []mode.Use{
		{File: workspace.FileReference{Project: 0, Path: "Dock.java"}, Line: 5},
		{File: workspace.FileReference{Project: 1, Path: "Lens.java"}, Line: 8},
		{File: workspace.FileReference{Project: 0, Path: "Dock.java"}, Line: 7},
	})
	return true
}

// models are a workspace of the projects, a queue that runs its work at once, the first built-in
// theme, no keys and a toast, as the window gives a mode.
func models(projects []*project.Project) pane.Models {
	opened := workspace.New("", true)
	opened.Projects = projects
	appearance := theme.NewAppearance(nil, theme.BuiltIn()[0].Name, true, nil, "", nil)
	return pane.Models{Workspace: &opened, Work: work.New(true, func() {}), Appearance: &appearance, Keys: &frame.Keys{}, Toast: &pane.Toast{}, Projects: everyProject{}}
}

// lamps is the uses mode with the uses of Lamp in three projects, harbour with changes.
func lamps() (*Mode, *window) {
	fake := &window{models: models([]*project.Project{
		{Name: "quay", Path: "/quay"},
		{Name: "lighthouse", Path: "/lighthouse"},
		{Name: "harbour", Path: "/harbour", Changes: []versioncontrol.Change{{Path: "Keeper.java"}}},
	})}
	uses := New(nil)
	uses.Start(fake, fake.models)
	uses.SearchWith(fake)
	uses.SetUses("Lamp", 1, []mode.Use{
		{File: workspace.FileReference{Project: 0, Path: "Quay.java"}, Line: 4, Start: 4, End: 8},
		{File: workspace.FileReference{Project: 2, Path: "Keeper.java"}, Line: 9, Start: 2, End: 6},
		{File: workspace.FileReference{Project: 1, Path: "Lamp.java"}, Line: 3, Start: 13, End: 17},
		{File: workspace.FileReference{Project: 2, Path: "Keeper.java"}, Line: 2, Start: 7, End: 11},
	}, "")
	return uses, fake
}

func TestUsesGoTheNameOwnProjectFirstThenThoseWithChanges(test *testing.T) {
	uses, fake := lamps()
	for step := 0; step < 4; step++ {
		uses.step(1)
	}
	want := []string{"Lamp.java:3", "Keeper.java:2", "Keeper.java:9", "Quay.java:4"}
	for index, use := range fake.revealed {
		if got := use.File.Path + ":" + strconv.Itoa(use.Line); got != want[index] {
			test.Errorf("use %d is %s, want %s", index, got, want[index])
		}
	}
	if order := uses.ProjectOrder(); order[0] != 1 || order[1] != 2 {
		test.Errorf("the projects go %v", order)
	}
}

func TestTickingAUseCountsItSeenAndGoesOn(test *testing.T) {
	uses, fake := lamps()
	uses.step(1)
	uses.tick()
	if uses.Header() != "1 of 4 seen" || len(fake.revealed) != 2 {
		test.Errorf("after a tick the header says %q, %d uses opened", uses.Header(), len(fake.revealed))
	}
	decoration := uses.Decorate(sidebar.Row{Kind: sidebar.FileRow, Project: 1, Path: "Lamp.java"})
	if decoration.Mark != sidebar.DoneMark || decoration.Words[0].Text != "1" {
		test.Errorf("the file whose use was seen shows %+v", decoration)
	}
}

func TestTheGraphOfTheNamePutsItsUsersOnEitherSide(test *testing.T) {
	uses, _ := lamps()
	graph := uses.nameGraph.scene(&uses.found, uses.models.Workspace.Projects)
	files, groups, left, right := 0, 0, 0, 0
	for _, each := range graph.boxes[1:] {
		switch each.kind {
		case groupBox:
			groups++
			if each.x < 0 {
				left++
			} else {
				right++
			}
		case litBox:
			files++
		}
	}
	if groups != 3 || files != 3 || left != 2 || right != 1 || len(graph.arrows) != 3 {
		test.Errorf("%d projects (%d left, %d right), %d files and %d arrows", groups, left, right, files, len(graph.arrows))
	}
}

func TestProjectsNothingDependsOnAreAtTheTop(test *testing.T) {
	uses, _ := lamps()
	uses.projectsGraph.builds = []builds.Build{{}, {}, {}}
	uses.projectsGraph.links = [][]int{{1}, nil, {0, 1}} // quay needs lighthouse; harbour needs both
	layers := uses.projectsGraph.layers([]int{0, 1, 2})
	if len(layers) != 3 || layers[0][0] != 2 || layers[1][0] != 0 || layers[2][0] != 1 {
		test.Errorf("the layers are %v, want [[2] [0] [1]]", layers)
	}
	graph := uses.projectsGraph.scene(uses.models.Workspace.Projects, []bool{true, true, true}, &uses.found)
	if len(graph.boxes) != 3 || len(graph.arrows) != 3 {
		test.Errorf("%d projects, %d arrows", len(graph.boxes), len(graph.arrows))
	}
}

func TestACanvasFitsItsSceneAndFindsTheBoxUnderThePointer(test *testing.T) {
	uses, _ := lamps()
	graph := uses.nameGraph.scene(&uses.found, uses.models.Workspace.Projects)
	area := draw2d.Rectangle{X: 100, Y: 50, Width: 800, Height: 600}
	shown := canvas{area: area}
	shown.fit(graph)
	for _, each := range graph.boxes {
		left, top := shown.toScreen(each.x, each.y)
		if left < area.X || top < area.Y || left+each.width*shown.zoom > area.Right() || top+each.height*shown.zoom > area.Bottom() {
			test.Fatalf("a box is out of sight at %v, %v", left, top)
		}
	}
	centre := graph.boxes[0]
	x, y := shown.toScreen(centre.x+centre.width/2, centre.y+centre.height/2)
	if found := shown.boxAt(graph, x, y); found != 0 {
		test.Errorf("under the name's middle is box %d", found)
	}
}

func TestAFileOfTheNameGraphOpensALevelFurther(test *testing.T) {
	uses, fake := lamps()
	keeper := workspace.FileReference{Project: 2, Path: "Keeper.java"}
	uses.open(keeper)
	graph := uses.nameGraph.scene(&uses.found, uses.models.Workspace.Projects)
	var callers []box
	for _, each := range graph.boxes {
		if each.reveals {
			callers = append(callers, each)
		}
	}
	if len(callers) != 2 || callers[0].label != "quay · Dock.java" || callers[0].detail != "2" || callers[1].label != "lighthouse · Lens.java" {
		test.Fatalf("the callers are %+v", callers)
	}
	if len(graph.arrows) != 5 || !hasLabel(graph, "Keeper.java › Keeper") {
		test.Errorf("%d arrows, and the file is not labelled with its class", len(graph.arrows))
	}
	for _, each := range graph.boxes {
		if each.label == "Keeper.java › Keeper" && (each.x < 0) != (callers[0].x < 0) {
			test.Error("the callers are not on the file's side")
		}
	}
	uses.open(keeper)
	if graph := uses.nameGraph.scene(&uses.found, uses.models.Workspace.Projects); len(graph.arrows) != 3 || fake.models.Toast.Text() != "" {
		test.Errorf("closed again it has %d arrows, and toasts %q", len(graph.arrows), fake.models.Toast.Text())
	}
}

// hasLabel tells whether a scene has a box with a label.
func hasLabel(graph scene, label string) bool {
	for _, each := range graph.boxes {
		if each.label == label {
			return true
		}
	}
	return false
}

func TestUsesNoServerConfirmedAreCountedApart(test *testing.T) {
	uses, _ := lamps()
	found := append([]mode.Use{}, uses.found.uses...)
	found = append(found, mode.Use{File: workspace.FileReference{Project: 2, Path: "Pier.kt"}, Line: 5, Start: 10, End: 14, Probable: true})
	uses.SetUses("Lamp", 1, found, "")
	harbour := uses.Decorate(sidebar.Row{Kind: sidebar.ProjectRow, Project: 2})
	if len(harbour.Words) == 0 || harbour.Words[0].Text != "2+1?" {
		test.Errorf("harbour is counted %+v, want 2+1?", harbour.Words)
	}
	if header := uses.Header(); header != "0 of 5 seen · 1 probable" {
		test.Errorf("the header says %q", header)
	}
	graph := uses.nameGraph.scene(&uses.found, uses.models.Workspace.Projects)
	for _, each := range graph.boxes {
		if each.label == "Pier.kt" && (each.detail != "1?" || each.kind != plainBox) {
			test.Errorf("Pier.kt's box says %q, drawn as %d", each.detail, each.kind)
		}
	}
	if !hasLabel(graph, "Pier.kt") {
		test.Error("Pier.kt has no box in the graph of the name")
	}
}

func TestTheGraphsTextTakesFewSizesWhateverTheZoom(test *testing.T) {
	sizes := map[float32]bool{}
	for zoom := float32(0.05); zoom <= 4; zoom *= 1.01 {
		size := textSize(zoom)
		sizes[size] = true
		if size > boxText*zoom {
			test.Errorf("at zoom %.2f the text is %v, larger than its box's %v", zoom, size, boxText*zoom)
		}
	}
	if len(sizes) > len(textSizes)+1 {
		test.Errorf("zooming draws the text at %d sizes", len(sizes))
	}
	if textSize(0.3) != 0 {
		test.Error("text too small to read is drawn")
	}
}

// Neither drawing again nor zooming within a level draws a piece anew, and no piece is large.
func TestTheGraphsArrowsAreDrawnOnceAndKept(test *testing.T) {
	graph := scene{boxes: []box{{x: 0, y: 0, width: 120, height: 40}, {x: 900, y: 700, width: 120, height: 40}}, arrows: []arrow{{0, 1}}}
	look := theme.BuiltIn()[0].Look
	shown := &canvas{zoom: 1, area: draw2d.Rectangle{Width: 1200, Height: 900}}
	pictures := func() map[*draw2d.Image]bool {
		drawing := &draw2d.List{}
		shown.paint(drawing, look, graph)
		found := map[*draw2d.Image]bool{}
		for _, command := range drawing.Commands {
			if command.Kind == draw2d.ImageKind {
				found[command.Picture] = true
			}
		}
		return found
	}
	shown.zoom = 1.2
	_ = pictures()
	drawn := len(shown.pieces)
	if drawn == 0 {
		test.Fatal("no arrow was drawn")
	}
	for _, zoom := range []float32{1.2, 1.3, 1.4} { // the same frame again, then wheel steps within a level
		shown.zoom = zoom
		_ = pictures()
		if len(shown.pieces) != drawn {
			test.Errorf("at zoom %.2f, %d pieces were drawn anew", zoom, len(shown.pieces)-drawn)
		}
	}
	for zoom := float32(0.1); zoom <= 4; zoom *= 1.12 {
		shown.zoom = zoom
		for picture := range pictures() {
			if width, height := picture.Size(); width*height > 160*160 {
				test.Errorf("at zoom %.2f a piece of an arrow is %d×%d", zoom, width, height)
			}
		}
	}
}

// The counts are kept as uses are ticked, not walked each frame, so they must follow every change:
// a file unticked again, and uses found again with fewer of them.
func TestTheSeenCountFollowsTicksUnticksAndANewList(test *testing.T) {
	uses, _ := lamps()
	keeper := workspace.FileReference{Project: 2, Path: "Keeper.java"}
	uses.Press(keeper, false)
	if uses.Header() != "2 of 4 seen" {
		test.Fatalf("after ticking Keeper.java the header says %q", uses.Header())
	}
	uses.Press(keeper, false)
	if uses.Header() != "0 of 4 seen" {
		test.Fatalf("after unticking it again the header says %q", uses.Header())
	}
	uses.Press(keeper, false)
	uses.SetUses("Lamp", 1, []mode.Use{{File: keeper, Line: 9, Start: 2, End: 6}}, "")
	if uses.Header() != "1 of 1 seen" {
		test.Errorf("with one use left, ticked before, the header says %q", uses.Header())
	}
}

func TestAFolderCountsOnlyTheUsesInsideItAndTheTicksOfThem(test *testing.T) {
	uses, _ := lamps()
	inside := workspace.FileReference{Project: 0, Path: "lamps/Wick.java"}
	beside := workspace.FileReference{Project: 0, Path: "lampshade/Shade.java"}
	found := append([]mode.Use{}, uses.found.uses...)
	found = append(found, mode.Use{File: inside, Line: 1, Start: 1, End: 5}, mode.Use{File: beside, Line: 1, Start: 1, End: 5})
	uses.SetUses("Lamp", 1, found, "")
	folder := sidebar.Row{Kind: sidebar.FolderRow, Project: 0, Path: "lamps"}
	if words := uses.Decorate(folder).Words; len(words) == 0 || words[0].Text != "1" || words[0].Ink != sidebar.WarningInk {
		test.Errorf("the folder lamps is counted %+v, want 1 not seen", words)
	}
	uses.Press(inside, false)
	if words := uses.Decorate(folder).Words; words[0].Ink != sidebar.PositiveInk || uses.Header() != "1 of 6 seen" {
		test.Errorf("after its file is pressed the folder shows %+v, the header %q", words, uses.Header())
	}
}

// Two names spelt alike in two projects are two names: the uses ticked of one are not the other's.
func TestTheSameNameAskedInAnotherProjectStartsWithNothingSeen(test *testing.T) {
	uses, _ := lamps()
	keeper := workspace.FileReference{Project: 2, Path: "Keeper.java"}
	uses.Press(keeper, false)
	uses.SetUses("Lamp", 2, []mode.Use{{File: keeper, Line: 9, Start: 2, End: 6}}, "")
	if uses.Header() != "0 of 1 seen" {
		test.Errorf("Lamp asked in harbour after Lamp of lighthouse says %q, want 0 of 1 seen", uses.Header())
	}
}

func TestTheViewerIsGivenTheUsesOfTheFileItShowsByLine(test *testing.T) {
	uses, _ := lamps()
	marked := uses.UsesIn(workspace.FileReference{Project: 2, Path: "Keeper.java"})
	if len(marked) != 2 || len(marked[2]) != 1 || marked[2][0].Start != 7 || len(marked[9]) != 1 {
		test.Errorf("Keeper.java's uses are marked %v, want one on line 2 from character 7 and one on line 9", marked)
	}
	if marked := uses.UsesIn(workspace.FileReference{Project: 0, Path: "Beacon.java"}); marked != nil {
		test.Errorf("a file with no use has %v marked", marked)
	}
}
