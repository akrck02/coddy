// The fake plugin answers as a plugin does, for the tests: each action does one thing a real
// plugin may. With the argument "other-version" it answers initialize with another protocol version.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/akrck02/coddy/sdk"
	"github.com/akrck02/coddy/sdk/jsonrpc"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "other-version" {
		answerAnotherVersion()
		return
	}
	if err := sdk.Serve(sdk.Handlers{Initialize: keep, RunAction: run, VersionControl: fakeControl{}, ReviewSource: fakeReviews{}, DrawMode: newFakeScreen().Answer}); err != nil {
		log.Fatal(err)
	}
}

var settings map[string]any

func keep(given map[string]any) { settings = given }

func run(params sdk.ActionParams) (sdk.ActionResult, error) {
	switch params.Action {
	case "greeting":
		return sdk.ActionResult{Note: fmt.Sprint(settings["greeting"])}, nil
	case "note":
		return sdk.ActionResult{Note: "noted " + params.File}, nil
	case "make":
		made := params.File + ".out"
		if err := os.WriteFile(made, []byte("made"), 0o644); err != nil {
			return sdk.ActionResult{}, err
		}
		return sdk.ActionResult{Created: made}, nil
	case "crash":
		os.Exit(3)
	case "slow":
		time.Sleep(time.Minute)
	}
	return sdk.ActionResult{}, jsonrpc.UnknownMethod
}

// answerAnotherVersion answers every request with another protocol version, until Coddy closes.
func answerAnotherVersion() {
	conn := jsonrpc.NewConn(os.Stdin, os.Stdout, func(string, json.RawMessage) (any, error) {
		return sdk.InitializeResult{ProtocolVersion: sdk.ProtocolVersion + 1}, nil
	})
	<-conn.Done()
}
