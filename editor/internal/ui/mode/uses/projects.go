package uses

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/builds"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	ui "github.com/akrck02/go-ui"
)

// projectsGraph is the graph of the repositories and what they depend on, read from their builds,
// and what it keeps between frames.
type projectsGraph struct {
	// readers read the projects' builds
	readers []builds.Reader
	canvas  canvas
	builds  []builds.Build
	links   [][]int
	readFor []*project.Project // the projects the builds were read for
	reading bool
	// kept is the graph as laid out last, for the projects shown then (keptShown); shown is room
	// reused to tell which are shown now
	kept             *scene
	keptShown, shown []bool
	// caption is the line under the graph, made again only when what it says changes
	caption kept.Value[captionWords, string]
}

// captionWords are what the line under the graph says: the name lit, and how many dependencies
// the builds declare in a way not read.
type captionWords struct {
	name          string
	notUnderstood int
}

// forget has the graph laid out again, as what it lights changed.
func (graph *projectsGraph) forget() { graph.kept = nil }

const (
	layerGap   = 90 // between a layer of projects and the next
	projectGap = 24 // between two projects of a layer
	projectTop = 36 // a project box's height
)

// readBuilds reads, in the background, what each project's build depends on, once per set of
// projects read.
func (graph *projectsGraph) readBuilds(models pane.Models) {
	projects := models.Workspace.Projects
	if graph.reading || slices.Equal(graph.readFor, projects) {
		return // a project read again is a new one, so the same pointers are the same projects
	}
	type reading struct {
		path  string
		files []string
	}
	var asked []reading
	for _, project := range projects {
		asked = append(asked, reading{project.Path, project.Files})
	}
	readFor := append([]*project.Project(nil), projects...)
	readers := graph.readers
	graph.reading = true
	models.Work.Run("read builds", func(stop context.Context) func() {
		read := make([]builds.Build, len(asked))
		for index, each := range asked {
			read[index] = builds.Read(each.path, each.files, readers)
		}
		return func() {
			graph.builds, graph.links = read, builds.Links(read)
			graph.readFor, graph.reading = readFor, false
			graph.kept = nil
			graph.canvas.fitted = false
		}
	})
}

// layers puts each project in sight in a layer: those nothing depends on at the top, each other
// one a layer under the lowest project that depends on it.
func (graph *projectsGraph) layers(inSight []int) [][]int {
	shown := map[int]bool{}
	for _, project := range inSight {
		shown[project] = true
	}
	layer := map[int]int{}
	var place func(project, depth int, path map[int]bool)
	place = func(project, depth int, path map[int]bool) {
		if path[project] || layer[project] > depth {
			return // a cycle, or placed lower already
		}
		layer[project] = depth
		path[project] = true
		for _, dependency := range graph.links[project] {
			if shown[dependency] {
				place(dependency, depth+1, path)
			}
		}
		delete(path, project)
	}
	for _, project := range inSight {
		if _, placed := layer[project]; !placed || layer[project] == 0 {
			place(project, layer[project], map[int]bool{})
		}
	}
	var layers [][]int
	for _, project := range inSight {
		for len(layers) <= layer[project] {
			layers = append(layers, nil)
		}
		layers[layer[project]] = append(layers[layer[project]], project)
	}
	return layers
}

// keptScene is the graph, laid out again only when the builds, the uses or the projects shown change.
func (graph *projectsGraph) keptScene(inSight pane.Projects, projects []*project.Project, found *found) scene {
	shown := graph.shown[:0]
	for _, project := range projects {
		shown = append(shown, !inSight.Hidden(project))
	}
	graph.shown = shown
	if graph.kept == nil || !slices.Equal(shown, graph.keptShown) {
		laid := graph.scene(projects, shown, found)
		graph.kept = &laid
		graph.keptShown = append(graph.keptShown[:0], shown...)
	}
	return *graph.kept
}

// scene lays the projects in sight out in layers, each with an arrow to each project it
// depends on; those with changes edged, those that use the name lit. A box's target is its project.
func (graph *projectsGraph) scene(projects []*project.Project, shown []bool, found *found) scene {
	var inSight []int
	for index := range projects {
		if shown[index] && index < len(graph.links) {
			inSight = append(inSight, index)
		}
	}
	counts := map[int]int{}
	for _, use := range found.uses {
		counts[use.File.Project]++
	}
	var laid scene
	placed := map[int]int{} // the box of each project
	for depth, layer := range graph.layers(inSight) {
		sort.Slice(layer, func(first, second int) bool { return projects[layer[first]].Name < projects[layer[second]].Name })
		placeLayer(&laid, projects, placed, layer, float32(depth)*(projectTop+layerGap), counts)
	}
	for _, project := range inSight {
		for _, dependency := range graph.links[project] {
			if to, isShown := placed[dependency]; isShown {
				laid.arrows = append(laid.arrows, arrow{from: placed[project], to: to})
			}
		}
	}
	return laid
}

// placeLayer lays a layer of projects out in a row, centred on 0.
func placeLayer(laid *scene, projects []*project.Project, placed map[int]int, layer []int, y float32, counts map[int]int) {
	widths, total := make([]float32, len(layer)), float32(0)
	for index, project := range layer {
		widths[index] = textWidth(projects[project].Name) + 36
		if counts[project] > 0 {
			widths[index] += textWidth(fmt.Sprint(counts[project])) + 10
		}
		total += widths[index] + projectGap
	}
	x := -total / 2
	for index, project := range layer {
		model := projects[project]
		kind := plainBox
		switch {
		case counts[project] > 0 && len(model.Changes) > 0:
			kind = litChanged
		case counts[project] > 0:
			kind = litBox
		case len(model.Changes) > 0:
			kind = changedBox
		}
		detail := ""
		if counts[project] > 0 {
			detail = fmt.Sprint(counts[project])
		}
		placed[project] = len(laid.boxes)
		laid.boxes = append(laid.boxes, box{x: x, y: y, width: widths[index], height: projectTop,
			label: model.Name, detail: detail, kind: kind, target: project})
		x += widths[index] + projectGap
	}
}

// build shows the repositories and what they depend on, those with uses found lit; what their
// builds say that could not be read is listed under it.
func (graph *projectsGraph) build(context *ui.Context, window mode.Window, models pane.Models, found *found) {
	graph.readBuilds(models)
	if graph.links == nil {
		context.Caption("Reading the projects' builds…")
		return
	}
	projects := models.Workspace.Projects
	laid := graph.keptScene(models.Projects, projects, found)
	if clicked := graph.canvas.build(context, *models.Keys, models.Appearance.Look(), laid); clicked >= 0 {
		chosen := laid.boxes[clicked].target
		models.Toast.Say(projects[chosen].Name + " publishes " + strings.Join(graph.builds[chosen].Publishes, ", "))
	}
	context.Caption(graph.caption.Of(captionWords{found.name, graph.notUnderstood()}, projectsCaption))
}

// notUnderstood is how many dependencies the builds declare in a way not read.
func (graph *projectsGraph) notUnderstood() int {
	count := 0
	for _, build := range graph.builds {
		count += len(build.NotUnderstood)
	}
	return count
}

// projectsCaption is the line under the graph: what it shows, and the dependencies not
// understood, if any.
func projectsCaption(words captionWords) string {
	caption := "Edged: changed · lit: uses " + words.name + " · the wheel zooms · drag to move · 0 fits it in again"
	if words.notUnderstood == 0 {
		return caption
	}
	return fmt.Sprintf("%d dependencies not understood (a catalog, or made in code) · ", words.notUnderstood) + caption
}
