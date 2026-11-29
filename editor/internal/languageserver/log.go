package languageserver

import (
	"encoding/json"
	"strings"
	"time"
)

// Message is a line a server logged or showed.
type Message struct {
	At    time.Time
	Error bool
	Text  string
}

// logLength is how many of a server's messages are kept.
const logLength = 50

// noteLog keeps a message a server logged or showed.
func (client *Client) noteLog(params json.RawMessage) {
	var logged struct {
		Type    int    `json:"type"`
		Message string `json:"message"`
	}
	if json.Unmarshal(params, &logged) != nil || strings.TrimSpace(logged.Message) == "" {
		return
	}
	client.lock.Lock()
	defer client.lock.Unlock()
	first, _, _ := strings.Cut(strings.TrimSpace(logged.Message), "\n")
	client.log = append(client.log, Message{At: time.Now(), Error: logged.Type == 1, Text: first})
	if len(client.log) > logLength {
		client.log = client.log[len(client.log)-logLength:]
	}
	client.changed()
}
