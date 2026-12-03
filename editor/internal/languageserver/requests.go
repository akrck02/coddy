package languageserver

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/akrck02/coddy/sdk/jsonrpc"
	"github.com/akrck02/go-renderer/failure"
)

// Definition is where the name at a place of a document is declared.
func (client *Client) Definition(requestContext context.Context, path string, at Position) ([]Location, error) {
	return client.locations(requestContext, "textDocument/definition", path, at, nil)
}

// References are every place the name at a place of a document is used, its declaration included.
func (client *Client) References(requestContext context.Context, path string, at Position) ([]Location, error) {
	return client.locations(requestContext, "textDocument/references", path, at, map[string]bool{"includeDeclaration": true})
}

// locations asks a request whose answer is a location, a list of them, or nothing.
func (client *Client) locations(requestContext context.Context, method, path string, at Position, context any) ([]Location, error) {
	params := map[string]any{"textDocument": TextDocumentIdentifier{URI: FileURI(path)}, "position": at}
	if context != nil {
		params["context"] = context
	}
	raw, err := client.ask(requestContext, method, params, func(raw json.RawMessage) bool {
		found, _ := decodeLocations(raw)
		return len(found) == 0
	})
	if err != nil {
		return nil, err
	}
	return decodeLocations(raw)
}

// decodeLocations reads a Location, a list of them, or a list of LocationLinks.
func decodeLocations(raw json.RawMessage) ([]Location, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		return nil, nil
	}
	if strings.HasPrefix(text, "{") {
		raw = json.RawMessage("[" + text + "]")
	}
	var items []struct {
		Location
		TargetURI   string `json:"targetUri"`
		TargetRange Range  `json:"targetSelectionRange"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, failure.Wrap(jsonrpc.BadMessage, "locations", err)
	}
	locations := make([]Location, len(items))
	for index, item := range items {
		locations[index] = item.Location
		if item.TargetURI != "" {
			locations[index] = Location{URI: item.TargetURI, Range: item.TargetRange}
		}
	}
	return locations, nil
}

// Hover is the text the server shows for the name at a place: its type and documentation, as
// Markdown; "" when it has none.
func (client *Client) Hover(requestContext context.Context, path string, at Position) (string, error) {
	params := TextDocumentPositionParams{TextDocument: TextDocumentIdentifier{URI: FileURI(path)}, Position: at}
	raw, err := client.ask(requestContext, "textDocument/hover", params, func(raw json.RawMessage) bool { return hoverOf(raw) == "" })
	if err != nil {
		return "", err
	}
	return hoverOf(raw), nil
}

// hoverOf is the text of a hover's answer; "" for none.
func hoverOf(raw json.RawMessage) string {
	var answer struct {
		Contents json.RawMessage `json:"contents"`
	}
	if json.Unmarshal(raw, &answer) != nil {
		return ""
	}
	return hoverText(answer.Contents)
}

// hoverText reads a hover's contents: MarkupContent, a MarkedString, or a list of them.
func hoverText(raw json.RawMessage) string {
	var plain string
	if json.Unmarshal(raw, &plain) == nil {
		return plain
	}
	var markup struct {
		Language string `json:"language"`
		Value    string `json:"value"`
	}
	if json.Unmarshal(raw, &markup) == nil && markup.Value != "" {
		if markup.Language != "" {
			return "```" + markup.Language + "\n" + markup.Value + "\n```"
		}
		return markup.Value
	}
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return ""
	}
	parts := make([]string, 0, len(list))
	for _, item := range list {
		if text := hoverText(item); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n\n")
}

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
	client.report.noteAsked()
	defer client.report.noteAsked()
	if !client.report.isReady() {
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

// Symbol is a declaration of a document; Selection is where its name is.
type Symbol struct {
	Name      string   `json:"name"`
	Range     Range    `json:"range"`
	Selection Range    `json:"selectionRange"`
	Children  []Symbol `json:"children"`
}

// Symbols are the declarations of a document, as the server sees them.
func (client *Client) Symbols(requestContext context.Context, path string) ([]Symbol, error) {
	params := map[string]any{"textDocument": TextDocumentIdentifier{URI: FileURI(path)}}
	raw, err := client.ask(requestContext, "textDocument/documentSymbol", params, func(raw json.RawMessage) bool {
		return len(raw) == 0 || string(raw) == "null" || string(raw) == "[]"
	})
	if err != nil {
		return nil, err
	}
	var symbols []Symbol
	if json.Unmarshal(raw, &symbols) != nil {
		return nil, nil
	}
	// a server that answers with SymbolInformation gives a location instead of a range
	var flat []struct {
		Location Location `json:"location"`
	}
	if json.Unmarshal(raw, &flat) == nil {
		for index := range symbols {
			if index < len(flat) && symbols[index].Range == (Range{}) {
				symbols[index].Range, symbols[index].Selection = flat[index].Location.Range, flat[index].Location.Range
			}
		}
	}
	return symbols, nil
}

// Enclosing is the innermost declaration a place is in, not counting one whose name is there.
func Enclosing(symbols []Symbol, at Position) (Symbol, bool) {
	for _, symbol := range symbols {
		if !contains(symbol.Range, at) {
			continue
		}
		if inner, found := Enclosing(symbol.Children, at); found {
			return inner, true
		}
		if !contains(symbol.Selection, at) {
			return symbol, true
		}
	}
	return Symbol{}, false
}

// contains tells whether a place is in a range, its end left out.
func contains(span Range, at Position) bool {
	after := at.Line > span.Start.Line || at.Line == span.Start.Line && at.Character >= span.Start.Character
	before := at.Line < span.End.Line || at.Line == span.End.Line && at.Character < span.End.Character
	return after && before
}
