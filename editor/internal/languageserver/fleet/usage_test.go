package fleet

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/work"
)

func TestAServersUsageIsUnsaidUntilMeasuredAndNamesAnIndexOnlyWhenItHasOne(test *testing.T) {
	fleet := New(Settings{}, quiet(), work.New(true, func() {}), func() {})
	running := fleet.at("lampls")
	running.client = &languageserver.Client{Server: languageserver.Server{Name: "lampls"}}
	running.usage = usage{memory: 300 << 20}
	usageShown := func() string {
		fleet.touched() // as a measure that lands does
		return fleet.Views()[0].Usage
	}
	if said := usageShown(); said != "" {
		test.Errorf("a server not measured yet says it takes %q", said)
	}
	running.measured = true
	if said := usageShown(); said != "memory 300 MB" {
		test.Errorf("a server with no index says it takes %q, want memory 300 MB", said)
	}
	running.usage.index = 4 << 30
	if said := usageShown(); said != "memory 300 MB · index 4.0 GB" {
		test.Errorf("a server with an index says it takes %q, want memory 300 MB · index 4.0 GB", said)
	}
}
