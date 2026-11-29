package plugins

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/sdk"
)

// VersionControlContribution is a version control a plugin gives, and the file or folder that
// marks its repositories (".hg").
type VersionControlContribution struct {
	Name   string `json:"name"`
	Marker string `json:"marker"`
}

// VersionControl reads repositories through the plugin. Its methods wait for the plugin, so they
// run off the frame.
//
// TODO(akrck02): a version control's failure shows on its project, not yet in the plugin's state
// in the settings, which Tell keeps on the frame goroutine.
func (plugin *Plugin) VersionControl() versioncontrol.VersionControl { return pluginControl{plugin} }

type pluginControl struct{ plugin *Plugin }

func (control pluginControl) Branch(folder string) (string, error) {
	return Ask(context.Background(), control.plugin, sdk.BranchMethod, sdk.FolderParams{Folder: folder})
}

func (control pluginControl) DefaultBase(folder string) (string, error) {
	return Ask(context.Background(), control.plugin, sdk.DefaultBaseMethod, sdk.FolderParams{Folder: folder})
}

func (control pluginControl) Files(stop context.Context, folder string) ([]string, error) {
	return Ask(stop, control.plugin, sdk.FilesMethod, sdk.FolderParams{Folder: folder})
}

func (control pluginControl) Changes(stop context.Context, folder string, comparison versioncontrol.Comparison) ([]versioncontrol.Change, error) {
	answered, err := Ask(stop, control.plugin, sdk.ChangesMethod, compareParams(folder, comparison))
	changes := make([]versioncontrol.Change, 0, len(answered))
	for _, change := range answered {
		changes = append(changes, changeOf(change))
	}
	return changes, err
}

func (control pluginControl) ReadAt(folder, revision, path string) ([]byte, error) {
	text, err := Ask(context.Background(), control.plugin, sdk.ReadMethod, sdk.ReadParams{Folder: folder, Revision: revision, Path: path})
	return []byte(text), err
}

func (control pluginControl) Diff(folder string, comparison versioncontrol.Comparison, change versioncontrol.Change) (versioncontrol.FileDiff, error) {
	asked := sdk.DiffParams{CompareParams: compareParams(folder, comparison), Path: change.Path, OldPath: change.OldPath}
	unified, err := Ask(context.Background(), control.plugin, sdk.DiffMethod, asked)
	if err != nil {
		return versioncontrol.FileDiff{}, err
	}
	return versioncontrol.ParseUnifiedDiff([]byte(unified))
}

func compareParams(folder string, comparison versioncontrol.Comparison) sdk.CompareParams {
	return sdk.CompareParams{Folder: folder, Base: comparison.MergeBase, WorkingTree: comparison.WorkingTree}
}

// changeOf gives a file not renamed its own path as its old one, as git's changes have.
func changeOf(change sdk.Change) versioncontrol.Change {
	converted := versioncontrol.Change{Status: versioncontrol.Modified, Path: change.Path, OldPath: change.OldPath, Untracked: change.Untracked}
	if change.Status != "" {
		converted.Status = versioncontrol.StatusOf(change.Status[0])
	}
	if converted.OldPath == "" {
		converted.OldPath = change.Path
	}
	return converted
}
