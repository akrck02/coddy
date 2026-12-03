package main

import (
	"testing"

	"github.com/akrck02/coddy/editor/internal/languageserver"
	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/plugins/manifest"
)

// A plugin's server that misses a program would only fail to start.
func TestOnlyTheLanguageServersOfThePluginsOnAndMissingNothingRun(test *testing.T) {
	declaring := func(name string) *plugins.Plugin {
		return &plugins.Plugin{Manifest: manifest.Manifest{Name: name, Command: []string{name + "-server"}, Speaks: manifest.SpeaksLanguageServer,
			Contributes: manifest.Contributions{LanguageServer: &manifest.LanguageServer{Languages: []string{"python"}}}}}
	}
	on, off, missing := declaring("on"), declaring("off"), declaring("missing")
	on.Turn(true)
	missing.Turn(true)
	missing.Requires = []manifest.Requirement{{Program: "no-such-wick-here"}}
	missing.CheckRequirements()
	servers := serversFor("", "", 0, []*plugins.Plugin{on, off, missing})
	if len(servers) != 1 || servers[0].Name != "on-server" {
		test.Errorf("the servers are %+v, want only the server of the plugin on", servers)
	}
	if capture := serversFor("frame.png", "", 0, []*plugins.Plugin{on}); len(capture) != 0 {
		test.Errorf("a capture runs %d servers, want none", len(capture))
	}
}

func TestOnlyThePluginsOffAreRememberedForTheNextTime(test *testing.T) {
	first, second, third := &plugins.Plugin{}, &plugins.Plugin{}, &plugins.Plugin{}
	first.Name, second.Name, third.Name = "export-pdf", "python-lsp", "spell"
	first.Turn(true)
	third.Turn(true)
	if kept := pluginsOff([]*plugins.Plugin{first, second, third}); kept != "python-lsp" {
		test.Errorf("the plugins kept off are %q", kept)
	}
}

func TestTheFlagsSetTheMemoryAndIndexesOfThePluginServers(test *testing.T) {
	kotlin := &plugins.Plugin{Manifest: manifest.Manifest{Name: "kotlin", Command: []string{"kotlin-lsp"}, Speaks: manifest.SpeaksLanguageServer,
		Contributes: manifest.Contributions{LanguageServer: &manifest.LanguageServer{Languages: []string{"kotlin"},
			Memory: languageserver.Memory{Most: "2g"}, Index: languageserver.Index{Folder: "indexes", Keep: 1}}}}}
	kotlin.Turn(true)
	servers := serversFor("", "6g", 3, []*plugins.Plugin{kotlin})
	if len(servers) != 1 || servers[0].Memory.Most != "6g" || servers[0].Index.Keep != 3 {
		test.Errorf("the servers are %+v, want kotlin-lsp with 6g and 3 indexes", servers)
	}
}

func TestWithoutFlagsThePluginServersKeepTheirOwnMemoryAndIndexes(test *testing.T) {
	kotlin := &plugins.Plugin{Manifest: manifest.Manifest{Name: "kotlin", Command: []string{"kotlin-lsp"}, Speaks: manifest.SpeaksLanguageServer,
		Contributes: manifest.Contributions{LanguageServer: &manifest.LanguageServer{Languages: []string{"kotlin"},
			Memory: languageserver.Memory{Most: "2g"}, Index: languageserver.Index{Folder: "indexes", Keep: 1}}}}}
	python := &plugins.Plugin{Manifest: manifest.Manifest{Name: "python", Command: []string{"pylsp"}, Speaks: manifest.SpeaksLanguageServer,
		Contributes: manifest.Contributions{LanguageServer: &manifest.LanguageServer{Languages: []string{"python"}}}}}
	kotlin.Turn(true)
	python.Turn(true)
	kept := serversFor("", "", 0, []*plugins.Plugin{kotlin})
	if len(kept) != 1 || kept[0].Memory.Most != "2g" || kept[0].Index.Keep != 1 {
		test.Errorf("with no flag the servers are %+v, want kotlin-lsp with its own 2g and 1 index", kept)
	}
	asked := serversFor("", "6g", 3, []*plugins.Plugin{python})
	if len(asked) != 1 || asked[0].Memory.Most != "" || asked[0].Index.Keep != 0 {
		test.Errorf("a server that sets no memory nor index folder is given %+v", asked)
	}
}
