package languageserver

import (
	"context"
	"encoding/json"
	"time"

	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

// idleCheck is how often a request waiting for a busy server looks again.
const idleCheck = 200 * time.Millisecond

// waitIdle waits for the server to end the work it reports.
func (client *Client) waitIdle(requestContext context.Context) error {
	ticker := time.NewTicker(idleCheck)
	defer ticker.Stop()
	for client.Busy() {
		select {
		case <-ticker.C:
		case <-requestContext.Done():
			return failure.Wrap(jsonrpc.RequestFailed, "waiting for "+client.Server.Name+" to finish reading", requestContext.Err())
		case <-client.conn.Done():
			return failure.Wrap(jsonrpc.Stopped, client.Server.Name, client.conn.Err())
		}
	}
	return nil
}

// askTries is how many times a request answered with nothing by a busy server is asked again.
const askTries = 3

// ask sends a request at once, since a server still reading answers what it has read. An empty
// answer is asked again once the server is ready, or idle: kotlin-lsp answers empty while importing.
func (client *Client) ask(requestContext context.Context, method string, params any, empty func(json.RawMessage) bool) (json.RawMessage, error) {
	client.noteAsked()
	defer client.noteAsked()
	if !client.isReady() {
		var raw json.RawMessage
		if err := client.conn.Call(requestContext, method, params, &raw); err == nil && !empty(raw) {
			return raw, nil
		}
		if err := client.waitReady(requestContext); err != nil {
			return nil, err
		}
	}
	for try := 1; ; try++ {
		busy := client.Busy()
		var raw json.RawMessage
		if err := client.conn.Call(requestContext, method, params, &raw); err != nil {
			return nil, err
		}
		if !empty(raw) || !(busy || client.Busy()) || try == askTries {
			return raw, nil
		}
		if err := client.waitIdle(requestContext); err != nil {
			return nil, err
		}
	}
}

// noteAsked notes that the server was asked something, or answered.
func (client *Client) noteAsked() {
	client.lock.Lock()
	client.askedAt = time.Now()
	client.lock.Unlock()
}

// QuietSince is when the server was last asked, answered or ended its work; at least its start.
func (client *Client) QuietSince() time.Time {
	client.lock.Lock()
	defer client.lock.Unlock()
	quiet := client.started
	for _, moment := range []time.Time{client.readyAt, client.idleAt, client.askedAt} {
		if moment.After(quiet) {
			quiet = moment
		}
	}
	return quiet
}
