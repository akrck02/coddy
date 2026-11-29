package languageserver

import (
	"context"
	"time"

	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

// waitReady waits for the server to read the projects, since it answers nothing before.
func (client *Client) waitReady(requestContext context.Context) error {
	select {
	case <-client.report.ready:
		return nil
	case <-requestContext.Done():
		return failure.Wrap(jsonrpc.RequestFailed, "waiting for "+client.Server.Name+" to read the projects", requestContext.Err())
	case <-client.conn.Done():
		return failure.Wrap(jsonrpc.Stopped, client.Server.Name, client.conn.Err())
	}
}

// workGrace is how long a Ready.AfterWork server may take to begin work: kotlin-lsp took up to 24 s.
const workGrace = 45 * time.Second

// readyWithoutWork makes a Ready.AfterWork server ready when it begins no work within workGrace.
func (client *Client) readyWithoutWork() {
	timer := time.NewTimer(workGrace)
	defer timer.Stop()
	select {
	case <-client.exited:
		return
	case <-timer.C:
	}
	if !client.report.begun() {
		client.report.becomeReady()
	}
}
