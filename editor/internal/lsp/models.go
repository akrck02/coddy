package lsp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/akrck02/go-renderer/failure"
)

// kotlin-lsp imports every Gradle project on every start, which takes minutes. Given the kept model
// of a project whose build files did not change, it reads that from a stand-in folder instead.

// modelWait is how long a server is given to write the model it imported.
const modelWait = 2 * time.Minute

// chooseModels splits the projects into those read from a kept model and those to import.
func (client *Client) chooseModels(projects []string) {
	client.standIns, client.toImport = map[string]string{}, map[string]string{}
	for _, project := range projects {
		fingerprint := client.Server.Import.Gradle.Fingerprint(project)
		switch {
		case client.Server.Import.Gradle.HasModel(client.data, project, fingerprint):
			client.standIns[project] = client.Server.Import.Gradle.ModelFolder(client.data, project)
		case fingerprint != "":
			client.toImport[project] = fingerprint
		}
	}
}

// serverFolder is the folder a project is given to the server as: its stand-in, or itself.
func (client *Client) serverFolder(project string) string {
	client.lock.Lock()
	defer client.lock.Unlock()
	if standIn, found := client.standIns[project]; found {
		return standIn
	}
	return project
}

// projectOf is the project a folder the server names stands for: itself, unless it is a stand-in.
func (client *Client) projectOf(folder string) string {
	for project, standIn := range client.standIns {
		if standIn == folder {
			return project
		}
	}
	return folder
}

// buildTools tells kotlin-lsp to read each stand-in folder with its json importer.
func (client *Client) buildTools() map[string]string {
	tools := map[string]string{}
	for _, standIn := range client.standIns {
		tools[FileURI(standIn)] = ModelTool
	}
	return tools
}

// keepModels waits for the server to finish importing, then keeps the model of each project.
func (client *Client) keepModels() {
	ticker := time.NewTicker(gradleCheck)
	defer ticker.Stop()
	for !client.settled(time.Now()) {
		select {
		case <-client.exited:
			return
		case <-ticker.C:
		}
	}
	err := client.exportModels()
	client.lock.Lock()
	client.modelsAt, client.modelsErr = time.Now(), ""
	if err != nil {
		client.modelsErr = err.Error()
	}
	client.lock.Unlock()
	client.changed()
}

// exportModels asks the server for the model it imported and keeps each project's part of it. A
// project with no module there is imported again next time.
func (client *Client) exportModels() error {
	folder := client.Server.Import.Gradle.ExportFolder(client.data)
	_ = os.RemoveAll(folder) // what is left is written over; MkdirAll says if the folder cannot be made
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return failure.Wrap(BadModel, folder, err)
	}
	defer os.RemoveAll(folder)
	requestContext, cancel := context.WithTimeout(context.Background(), modelWait)
	defer cancel()
	arguments := map[string]any{"command": ExportCommand, "arguments": []string{folder}}
	if err := client.conn.Call(requestContext, "workspace/executeCommand", arguments, nil); err != nil {
		return err
	}
	content, err := os.ReadFile(filepath.Join(folder, ModelFile))
	var whole map[string]any
	if err == nil {
		err = json.Unmarshal(content, &whole)
	}
	if err != nil {
		return failure.Wrap(BadModel, ModelFile, err)
	}
	for project, fingerprint := range client.toImport {
		if part, modules := client.Server.Import.Gradle.ModelOf(whole, project); modules > 0 {
			if err := client.Server.Import.Gradle.KeepModel(client.data, project, fingerprint, part); err != nil {
				return failure.Wrap(BadModel, project, err)
			}
		}
	}
	if !client.anyProjectIn(whole) {
		return failure.Wrap(BadModel, "no project of the model exported", nil)
	}
	return nil
}

// anyProjectIn tells whether some project has modules in an exported model, or the model has none:
// modules of no project mean paths written in a way the reader does not know.
func (client *Client) anyProjectIn(whole map[string]any) bool {
	if client.Server.Import.Gradle.Modules(whole) == 0 {
		return true
	}
	for _, project := range client.Folders() { // a copy: the window changes the folders meanwhile
		if _, modules := client.Server.Import.Gradle.ModelOf(whole, project); modules > 0 {
			return true
		}
	}
	return false
}

// Models says how many projects were read from their model and how many imported, when models
// were kept last, and why not ("" when they were).
func (client *Client) Models() (fromModel, imported int, keptAt time.Time, why string) {
	client.lock.Lock()
	defer client.lock.Unlock()
	return len(client.standIns), len(client.toImport), client.modelsAt, client.modelsErr
}
