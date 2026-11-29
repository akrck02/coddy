package languageserver

import (
	"context"
	"time"

	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

// becomeReady marks the server as having read the projects.
func (client *Client) becomeReady() {
	client.readyOnce.Do(func() {
		client.lock.Lock()
		client.readyAt = time.Now()
		client.lock.Unlock()
		close(client.ready)
	})
	client.changed()
}

// isReady tells whether the server said it has read the projects, busy or not.
func (client *Client) isReady() bool {
	select {
	case <-client.ready:
		return true
	default:
		return false
	}
}

// Ready tells whether the server has read the projects and is not busy, so it answers in full.
func (client *Client) Ready() bool { return client.isReady() && !client.Busy() }

// waitReady waits for the server to read the projects, since it answers nothing before.
func (client *Client) waitReady(requestContext context.Context) error {
	select {
	case <-client.ready:
		return nil
	case <-requestContext.Done():
		return failure.Wrap(jsonrpc.RequestFailed, "waiting for "+client.Server.Name+" to read the projects", requestContext.Err())
	case <-client.conn.Done():
		return failure.Wrap(jsonrpc.Stopped, client.Server.Name, client.conn.Err())
	}
}

// Busy tells whether the server reports work still running.
func (client *Client) Busy() bool {
	client.lock.Lock()
	defer client.lock.Unlock()
	return len(client.working) > 0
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
	client.lock.Lock()
	begun := len(client.working) > 0 || len(client.imported) > 0
	client.lock.Unlock()
	if !begun {
		client.becomeReady()
	}
}
