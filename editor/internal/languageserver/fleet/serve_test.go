package fleet

import (
	"strconv"
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/document"
	"github.com/akrck02/coddy/editor/internal/work"
)

// benchmarkProjects is how many projects the window of a benchmark holds.
const benchmarkProjects = 20

// servingFleet is a fleet of a window with many projects, each with a Go and a Kotlin file, and
// the file open in the first project. Its servers are made by the benchmark that runs it.
func servingFleet(table []languageserver.Server) (*Fleet, OpenFile) {
	models := quiet()
	for index := range benchmarkProjects {
		path := "/harbour/lamp" + strconv.Itoa(index)
		models.Workspace.Projects = append(models.Workspace.Projects,
			&project.Project{Path: path, Files: []string{path + "/Lamp.kt", path + "/lamp.go"}})
	}
	fleet := New(Settings{Table: table}, models, work.New(true, func() {}), func() {})
	open := OpenFile{Project: "/harbour/lamp0", Path: "/harbour/lamp0/Lamp.kt", Document: &document.Document{Text: "class Lamp"}}
	return fleet, open
}

// servingCase is a server in a state, made for the file open by prepare.
type servingCase struct {
	name    string
	server  languageserver.Server
	prepare func(running *place, open OpenFile)
}

// runningAndTold makes the server of the file open run, told its text already.
func runningAndTold(running *place, open OpenFile) {
	running.client, running.told = &languageserver.Client{}, toldOf(open)
}

// servingCases are the frames Serve runs most: a server per root or for the whole window running,
// and one starting.
var servingCases = []servingCase{
	{"a server per root running", languageserver.Server{Name: "lampls", Languages: []string{"kotlin"}}, runningAndTold},
	{"a server for the window running", languageserver.Server{Name: "lampls", Languages: []string{"kotlin"}, OnePerWindow: true}, runningAndTold},
	{"a server starting", languageserver.Server{Name: "lampls", Languages: []string{"kotlin"}},
		func(running *place, _ OpenFile) { running.starting = true }},
}

// served is the fleet of a case, ready to serve its file open.
func (serving servingCase) served() (*Fleet, OpenFile) {
	fleet, open := servingFleet([]languageserver.Server{serving.server})
	_, key, _ := fleet.serverFor(open.Project, open.Path)
	serving.prepare(fleet.at(key), open)
	return fleet, open
}

// Serve runs every frame: when nothing changed, it only compares and makes nothing.
func TestServingAFrameWhereNothingChangedAllocatesNothing(test *testing.T) {
	for _, serving := range servingCases {
		fleet, open := serving.served()
		if allocations := testing.AllocsPerRun(100, func() { fleet.Serve(open) }); allocations != 0 {
			test.Errorf("with %s, a frame allocates %v times", serving.name, allocations)
		}
	}
}

func BenchmarkServe(benchmark *testing.B) {
	for _, serving := range servingCases {
		benchmark.Run(serving.name, func(benchmark *testing.B) {
			fleet, open := serving.served()
			benchmark.ReportAllocs()
			for benchmark.Loop() {
				fleet.Serve(open)
			}
		})
	}
}
