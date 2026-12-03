package datafolder

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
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

// Builds is what a build tool tells of a project.
type Builds interface {
	// Fingerprint names the project's build files as they are now; "" when it has none.
	Fingerprint(project string) string
	// CannotImport says why the project cannot be imported; "" when it can.
	CannotImport(project string) string
}

// ModelParts reads the model a server exported of every project it imported.
type ModelParts interface {
	// Part is a project's part of the whole model, and how many modules it holds.
	Part(whole map[string]any, project string) (map[string]any, int)
	Modules(whole map[string]any) int
}

// Models are the projects read from a kept model, by their stand-in folder, and those to import,
// by the fingerprint of their build files, as chosen before a server starts.
type Models struct {
	StandIns map[string]string
	ToImport map[string]string
}

// ChooseModels splits the projects into those read from a kept model and those to import, by
// the fingerprints builds gives their build files.
func ChooseModels(dataFolder string, server languageserver.Server, builds Builds, projects []string) Models {
	models := Models{StandIns: map[string]string{}, ToImport: map[string]string{}}
	for _, project := range projects {
		fingerprint := builds.Fingerprint(project)
		switch {
		case hasModel(dataFolder, server.Import.Models.File, project, fingerprint):
			models.StandIns[project] = modelFolder(dataFolder, project)
		case fingerprint != "":
			models.ToImport[project] = fingerprint
		}
	}
	return models
}

// modelFolder is the stand-in folder of a project's model, in a server's data folder.
func modelFolder(dataFolder, project string) string {
	hash := md5.Sum([]byte(project))
	return filepath.Join(dataFolder, modelsFolder, hex.EncodeToString(hash[:]))
}

// hasModel tells whether a project has a model kept with the fingerprint its build files have now.
func hasModel(dataFolder, file, project, fingerprint string) bool {
	if fingerprint == "" {
		return false
	}
	folder := modelFolder(dataFolder, project)
	kept, err := os.ReadFile(filepath.Join(folder, fingerprintFile))
	if err != nil || strings.TrimSpace(string(kept)) != fingerprint {
		return false
	}
	_, err = os.Stat(filepath.Join(folder, file))
	return err == nil
}

// keepModel keeps a project's model with the fingerprint of the build files it is of.
func keepModel(dataFolder, file, project, fingerprint string, model map[string]any) error {
	folder := modelFolder(dataFolder, project)
	content, err := json.Marshal(model)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, file), content, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, fingerprintFile), []byte(fingerprint+"\n"), 0o644)
}

// KeepModels asks a server that has imported for the model it made, and keeps each imported
// project's part of it. A project with no module there is imported again next time.
func KeepModels(client *languageserver.Client, parts ModelParts, models Models) error {
	data, export := client.DataFolder(), client.Server.Import.Models
	folder := filepath.Join(data, modelsFolder, exportFolder)
	_ = os.RemoveAll(folder) // what is left is written over; MkdirAll says if the folder cannot be made
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return failure.Wrap(BadModel, folder, err)
	}
	defer os.RemoveAll(folder)
	requestContext, cancel := context.WithTimeout(context.Background(), modelWait)
	defer cancel()
	if err := client.Execute(requestContext, export.Command, folder); err != nil {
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
	for project, fingerprint := range models.ToImport {
		if part, modules := parts.Part(whole, project); modules > 0 {
			if err := keepModel(data, export.File, project, fingerprint, part); err != nil {
				return failure.Wrap(BadModel, project, err)
			}
		}
	}
	if !anyProjectIn(parts, whole, client.Folders()) { // a copy: the window changes the folders meanwhile
		return failure.Wrap(BadModel, "no project of the model exported", nil)
	}
	return nil
}

// anyProjectIn tells whether some project has modules in an exported model, or the model has none:
// modules of no project mean paths written in a way the reader does not know.
func anyProjectIn(parts ModelParts, whole map[string]any, projects []string) bool {
	if parts.Modules(whole) == 0 {
		return true
	}
	for _, project := range projects {
		if _, modules := parts.Part(whole, project); modules > 0 {
			return true
		}
	}
	return false
}
