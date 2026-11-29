package languageserver

import (
	"context"
	"maps"
	"os"
	"path/filepath"
)

// initialize says who the reader is and what it can do.
func (client *Client) initialize(requestContext context.Context, root string, folders []string) error {
	if root != "" {
		folders = []string{root}
	}
	workspaceFolders, given := make([]map[string]string, len(folders)), make([]string, len(folders))
	for index, folder := range folders {
		given[index] = client.standIns.folderOf(folder)
		workspaceFolders[index] = map[string]string{"uri": FileURI(given[index]), "name": filepath.Base(folder)}
		client.report.noteFolder(folder, true)
	}
	params := map[string]any{
		"processId":        os.Getpid(),
		"clientInfo":       map[string]string{"name": "coddy"},
		"rootUri":          FileURI(firstOf(root, given)),
		"workspaceFolders": workspaceFolders,
		"capabilities":     capabilities,
	}
	if options := client.initializationOptions(folders); options != nil {
		params["initializationOptions"] = options
	}
	var answer struct {
		Capabilities struct {
			Workspace struct {
				WorkspaceFolders struct {
					Supported bool `json:"supported"`
				} `json:"workspaceFolders"`
			} `json:"workspace"`
		} `json:"capabilities"`
	}
	if err := client.conn.Call(requestContext, "initialize", params, &answer); err != nil {
		return err
	}
	client.followsFolders = answer.Capabilities.Workspace.WorkspaceFolders.Supported
	return client.conn.Notify("initialized", struct{}{})
}

// initializationOptions are the server's own options plus the settings, index folder, build tools
// and workspace folders it takes there.
func (client *Client) initializationOptions(folders []string) map[string]any {
	server := client.Server
	ownIndex := server.Index.Option != "" && client.index != ""
	if server.Settings == nil && !server.FoldersInOptions && !ownIndex && len(client.standIns) == 0 {
		return server.Options
	}
	options := maps.Clone(server.Options)
	if options == nil {
		options = map[string]any{}
	}
	if server.Settings != nil {
		options["settings"] = server.Settings
	}
	if ownIndex {
		options[server.Index.Option] = client.index
	}
	if len(client.standIns) > 0 {
		tools := map[string]string{} // each stand-in is read by the build tool that reads models
		for _, standIn := range client.standIns {
			tools[FileURI(standIn)] = server.Import.Models.Tool
		}
		options[server.Import.Models.Option] = tools
	}
	if server.FoldersInOptions {
		uris := make([]string, len(folders))
		for index, folder := range folders {
			uris[index] = FileURI(client.standIns.folderOf(folder))
		}
		options["workspaceFolders"] = uris
	}
	return options
}

// capabilities are what the reader asks of a server.
var capabilities = map[string]any{
	"textDocument": map[string]any{
		"synchronization": map[string]any{"didSave": false},
		"definition":      map[string]any{"linkSupport": false},
		"references":      map[string]any{},
		"hover":           map[string]any{"contentFormat": []string{"markdown", "plaintext"}},
		"documentSymbol":  map[string]any{"hierarchicalDocumentSymbolSupport": true},
	},
	"workspace": map[string]any{"workspaceFolders": true, "configuration": true, "applyEdit": false},
	"window":    map[string]any{"workDoneProgress": true},
}
