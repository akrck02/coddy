package languageserver

import "encoding/json"

// handle answers the server's own requests. It never applies an edit: no server changes a file.
func (client *Client) handle(method string, params json.RawMessage) (any, error) {
	switch {
	case method == "": // no server sends one: it keeps a method left undeclared from matching
		return nil, nil
	case method == client.Server.Import.Log.Method:
		client.noteImport(params)
		return nil, nil
	case method == client.Server.StatusMethod:
		client.noteStatus(params)
		return nil, nil
	}
	switch method {
	case "workspace/applyEdit":
		return map[string]any{"applied": false, "failureReason": "coddy does not let a language server edit files"}, nil
	case "$/progress":
		client.noteProgress(params)
	case "window/logMessage", "window/showMessage":
		client.noteLog(params)
	case "workspace/configuration":
		var asked struct {
			Items []struct {
				Section string `json:"section"`
			} `json:"items"`
		}
		_ = json.Unmarshal(params, &asked)       // an unreadable question gets the defaults
		answers := make([]any, len(asked.Items)) // null: the server's defaults
		for index, item := range asked.Items {
			answers[index] = client.Server.setting(item.Section)
		}
		return answers, nil
	}
	return nil, nil // registrations, progress and messages need no more than a reply
}
