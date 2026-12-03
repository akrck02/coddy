package uses

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// nameGraph is the graph of who uses the name, and what it keeps between frames.
type nameGraph struct {
	canvas canvas
	// opened are the files opened further: who uses the declaration a use of each is in
	opened map[workspace.FileReference]*opened
	// kept is the graph as laid out last; nil once what it shows changed
	kept *scene
}

// keptScene is the graph of the uses found, laid out again only after forget.
func (graph *nameGraph) keptScene(found *found, projects []*project.Project) scene {
	if graph.kept == nil {
		laid := graph.scene(found, projects)
		graph.kept = &laid
	}
	return *graph.kept
}

// forget has the graph laid out again, as what it shows changed.
func (graph *nameGraph) forget() { graph.kept = nil }

const (
	fileHeight = 26
	groupTop   = 34 // room for a project's name over its files
	groupGap   = 28
	sideGap    = 160 // between the name and the projects on either side
)

// scene lays out who uses the name: the name in the middle, the projects with uses on either
// side holding their files, an arrow from each file to the name; a file box's target is its first use.
func (graph *nameGraph) scene(found *found, projects []*project.Project) scene {
	label := found.name
	centre := box{x: -(textWidth(label) + 32) / 2, y: -20, width: textWidth(label) + 32, height: 40, label: label,
		kind: centreBox, target: -1}
	laid := scene{boxes: []box{centre}}
	sides, outer := [2]float32{}, [2]float32{} // how far down each side, and its callers, are filled
	for order, project := range found.projects() {
		side := order % 2
		height := graph.placeProject(&laid, found, projects, project, side, sides[side], &outer[side])
		sides[side] = max(sides[side]+height, outer[side]) + groupGap
	}
	centreAt(laid.boxes[1:], sides) // both sides centred on the name
	return laid
}

// placeProject lays out a project's box at a height of a side, holding its files, and the callers
// of those opened further; it gives the box's height.
func (graph *nameGraph) placeProject(laid *scene, found *found, projects []*project.Project, project, side int, top float32, outer *float32) float32 {
	centre := laid.boxes[0]
	files := found.filesOf(project)
	width := max(float32(180), textWidth(projects[project].Name)+30)
	for _, file := range files {
		width = max(width, textWidth(graph.fileLabel(file))+70)
	}
	height := groupTop + float32(len(files))*(fileHeight+6) + 6
	x := centre.x + centre.width + sideGap
	if side == 0 {
		x = centre.x - sideGap - width
	}
	laid.boxes = append(laid.boxes, box{x: x, y: top, width: width, height: height,
		label: projects[project].Name, kind: groupBox, target: -1})
	for row, file := range files {
		counted := found.ofFile(file)
		kind := plainBox // all its uses only probable
		if counted.uses > counted.probable {
			kind = litBox
		}
		laid.boxes = append(laid.boxes, box{x: x + 10, y: top + groupTop + float32(row)*(fileHeight+6),
			width: width - 20, height: fileHeight, label: graph.fileLabel(file), detail: counted.text(),
			kind: kind, target: found.byFile[file][0]})
		laid.arrows = append(laid.arrows, arrow{from: len(laid.boxes) - 1, to: 0})
		graph.placeCallers(laid, file, projects, len(laid.boxes)-1, side, outer)
	}
	return height
}

// centreAt moves each side's boxes up so the side is centred on the name, at 0.
func centreAt(boxes []box, sides [2]float32) {
	for index := range boxes {
		side := 1
		if boxes[index].x < 0 {
			side = 0
		}
		boxes[index].y -= (sides[side] - groupGap) / 2
	}
}

// buildNameGraph shows who uses the name; a click on a file opens it at its first use, a ⌘-click
// opens it a level further: who uses the declaration its use is in.
func (uses *Mode) buildNameGraph(context *ui.Context) {
	graph := uses.nameGraph.keptScene(&uses.found, uses.models.Workspace.Projects)
	keys := *uses.models.Keys
	if clicked := uses.nameGraph.canvas.build(context, keys, uses.models.Appearance.Look(), graph); clicked >= 0 {
		chosen := graph.boxes[clicked]
		switch {
		case chosen.reveals:
			uses.view = listView
			uses.window.RevealLine(chosen.use.File, chosen.use.Line)
		case chosen.target >= 0 && keys.Command():
			uses.open(uses.found.uses[chosen.target].File)
		case chosen.target >= 0:
			uses.goTo(chosen.target)
		}
	}
	context.Caption("A click opens the file at its first use · ⌘-click: who uses the method or class the use is in · " +
		"the wheel zooms · drag to move · 0 fits it in again")
}
