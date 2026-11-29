package languageserver

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/akrck02/go-renderer/failure"
)

// A server may import every project's build on every start, which takes minutes (kotlin-lsp's
// Gradle import). Given the kept model of a project whose build files did not change, it reads that
// from a stand-in folder instead.

// modelWait is how long a server is given to write the model it imported.
const modelWait = 2 * time.Minute

const (
	modelsFolder    = "models"      // in the server's data folder, a stand-in folder per project
	fingerprintFile = "build-files" // beside the model, the fingerprint of the build files it is of
	exportFolder    = "export"      // in modelsFolder, where the server writes the whole model
)

// keptModels are the projects read from a kept model, by their stand-in folder, and those to
// import, by the fingerprint of their build files. Both are fixed as the server starts.
type keptModels struct {
	data     string // the server's data folder
	file     string // the model's file in a stand-in folder
	standIns map[string]string
	toImport map[string]string
}

// chooseModels splits the projects into those read from a kept model and those to import.
func chooseModels(dataFolder string, export *ModelExport, builds Builds, projects []string) keptModels {
	models := keptModels{data: dataFolder, file: export.File, standIns: map[string]string{}, toImport: map[string]string{}}
	for _, project := range projects {
		fingerprint := builds.Fingerprint(project)
		switch {
		case models.has(project, fingerprint):
			models.standIns[project] = modelFolder(dataFolder, project)
		case fingerprint != "":
			models.toImport[project] = fingerprint
		}
	}
	return models
}

// folderOf is the folder a project is given to the server as: its stand-in, or itself.
func (models keptModels) folderOf(project string) string {
	if standIn, found := models.standIns[project]; found {
		return standIn
	}
	return project
}

// projectOf is the project a folder the server names stands for: itself, unless it is a stand-in.
func (models keptModels) projectOf(folder string) string {
	for project, standIn := range models.standIns {
		if standIn == folder {
			return project
		}
	}
	return folder
}

// buildTools tells the server to read each stand-in folder with the build tool that reads models.
func (models keptModels) buildTools(tool string) map[string]string {
	tools := map[string]string{}
	for _, standIn := range models.standIns {
		tools[FileURI(standIn)] = tool
	}
	return tools
}

// modelFolder is the stand-in folder of a project's model, in a server's data folder.
func modelFolder(dataFolder, project string) string {
	hash := md5.Sum([]byte(project))
	return filepath.Join(dataFolder, modelsFolder, hex.EncodeToString(hash[:]))
}

// has tells whether a project has a model kept with the fingerprint its build files have now.
func (models keptModels) has(project, fingerprint string) bool {
	if fingerprint == "" {
		return false
	}
	folder := modelFolder(models.data, project)
	kept, err := os.ReadFile(filepath.Join(folder, fingerprintFile))
	if err != nil || strings.TrimSpace(string(kept)) != fingerprint {
		return false
	}
	_, err = os.Stat(filepath.Join(folder, models.file))
	return err == nil
}

// keep keeps a project's model with the fingerprint of the build files it is of.
func (models keptModels) keep(project, fingerprint string, model map[string]any) error {
	folder := modelFolder(models.data, project)
	content, err := json.Marshal(model)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, models.file), content, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, fingerprintFile), []byte(fingerprint+"\n"), 0o644)
}

// keepModels waits for the server to finish importing, then keeps the model of each project.
func (client *Client) keepModels() {
	ticker := time.NewTicker(importCheck)
	defer ticker.Stop()
	for !client.report.Settled(time.Now()) {
		select {
		case <-client.exited:
			return
		case <-ticker.C:
		}
	}
	client.report.noteModels(client.exportModels())
}

// exportModels asks the server for the model it imported and keeps each project's part of it. A
// project with no module there is imported again next time.
func (client *Client) exportModels() error {
	folder := filepath.Join(client.data, modelsFolder, exportFolder)
	export := client.Server.Import.Models
	_ = os.RemoveAll(folder) // what is left is written over; MkdirAll says if the folder cannot be made
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return failure.Wrap(BadModel, folder, err)
	}
	defer os.RemoveAll(folder)
	requestContext, cancel := context.WithTimeout(context.Background(), modelWait)
	defer cancel()
	arguments := map[string]any{"command": export.Command, "arguments": []string{folder}}
	if err := client.conn.Call(requestContext, "workspace/executeCommand", arguments, nil); err != nil {
		return err
	}
	content, err := os.ReadFile(filepath.Join(folder, export.File))
	var whole map[string]any
	if err == nil {
		err = json.Unmarshal(content, &whole)
	}
	if err != nil {
		return failure.Wrap(BadModel, export.File, err)
	}
	for project, fingerprint := range client.models.toImport {
		if part, modules := client.Server.Import.Help.Parts.Part(whole, project); modules > 0 {
			if err := client.models.keep(project, fingerprint, part); err != nil {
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
	if client.Server.Import.Help.Parts.Modules(whole) == 0 {
		return true
	}
	for _, project := range client.Folders() { // a copy: the window changes the folders meanwhile
		if _, modules := client.Server.Import.Help.Parts.Part(whole, project); modules > 0 {
			return true
		}
	}
	return false
}

// Models says how many projects were read from their model and how many imported, when models
// were kept last, and why not ("" when they were).
func (client *Client) Models() (fromModel, imported int, keptAt time.Time, why string) {
	keptAt, why = client.report.modelsKept()
	return len(client.models.standIns), len(client.models.toImport), keptAt, why
}
