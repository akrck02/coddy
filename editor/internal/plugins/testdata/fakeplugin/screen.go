package main

import (
	"fmt"

	"github.com/akrck02/coddy/sdk/screen"
	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// fakeScreen is a button and a line counting frames and clicks, for tests to see both.
type fakeScreen struct {
	frames, clicks int
}

// newFakeScreen measures with Coddy's tests' fixed measurer, so no fonts are needed.
func newFakeScreen() *screen.Screen {
	counted := &fakeScreen{}
	return screen.NewWithMeasurer(counted.build, uitest.FixedMeasurer{})
}

func (counted *fakeScreen) build(context *ui.Context, _ *screen.Screen) {
	counted.frames++
	if context.Button("Count") {
		counted.clicks++
	}
	context.Text(fmt.Sprintf("frame %d, clicked %d", counted.frames, counted.clicks), ui.TextStyle{})
}
