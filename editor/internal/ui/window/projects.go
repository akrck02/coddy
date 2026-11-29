package window

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/tree"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// openFolders adds repositories, or the repositories inside folders, and reads them.
func (application *Window) openFolders(folders []string) {
	if application.viewer.Unsaved() {
		application.keepingEdits(func() { application.openFolders(folders) })
		return
	}
	application.workspace.Marked = application.markedVersionControls()
	application.workspace.AddFolders(folders)
	application.viewer.Close()
	application.reloadAll()
}

// closeAll forgets every project.
func (application *Window) closeAll() {
	if application.viewer.Unsaved() {
		application.keepingEdits(application.closeAll)
		return
	}
	application.workspace.Clear()
	application.viewer.Close()
	application.projectsChanged()
}

// reloadAll reads every project again: after a change of base, or to see new commits.
func (application *Window) reloadAll() {
	for index := range application.workspace.Projects {
		application.reload(index)
	}
	application.projectsChanged()
}

// reload reads one project again, on another goroutine.
func (application *Window) reload(index int) {
	path := application.workspace.Unread(index)
	options := application.LoadOptions(path)
	application.loading++
	settle := func() { application.loading-- } // also when a newer reading replaced this one
	snapshot, written := application.servers.Snapshot(path), application.servers.Written()
	application.work.RunSettling("project "+path, func(stop context.Context) func() {
		var loaded *project.Project
		var sorting error
		if !application.work.Read(stop, func() {
			loaded = project.Load(stop, path, options)
			sorting = written.SortOut(loaded, snapshot, options.WorkingTree)
		}) {
			return nil
		}
		return func() {
			if sorting != nil {
				application.toast = sorting.Error()
			}
			application.forgetDeclarations(path)
			application.workspace.Loaded(loaded)
			application.projectsChanged()
			application.viewer.Reopen(path, application.openFile)
		}
	}, settle)
}

// LoadOptions are how a project is read: against its base, with the changes not committed yet or not.
func (application *Window) LoadOptions(path string) project.LoadOptions {
	return application.workspace.LoadOptions(path)
}

// projectsChanged rebuilds what is made from the projects: the finder's files, the order of the
// changed files and the sidebar's rows.
func (application *Window) projectsChanged() {
	application.servers.ProjectsChanged()
	application.candidates = application.candidates[:0]
	application.changedOrder = application.changedOrder[:0]
	for index, project := range application.workspace.Projects {
		if application.Hidden(project) {
			continue
		}
		for _, path := range project.Files {
			_, changed := project.ChangeOf(path)
			application.candidates = append(application.candidates, finder.Candidate{
				Project: index, Path: path, Label: project.Name + "/" + path, Changed: changed,
			})
		}
		tree := tree.Build(project.ChangedPaths(), nil)
		walkFiles(tree, func(path string) {
			application.changedOrder = append(application.changedOrder, workspace.FileReference{Project: index, Path: path})
		})
	}
	application.finder.Stale = true
	application.sidebar.Invalidate()
	application.folder.shown = application.folder.shown && application.folder.project < len(application.workspace.Projects)
}

// projectIndex is where a project is in the list, by its path; -1 when it is not open.
func (application *Window) projectIndex(path string) int {
	for index, project := range application.workspace.Projects {
		if project.Path == path {
			return index
		}
	}
	return -1
}

// inScope tells whether a file is among those n, m and v go through: every project's, or only
// those of the project the sidebar is in.
func (application *Window) inScope(reference workspace.FileReference) bool {
	entered := application.sidebar.Entered
	return entered == "" || application.workspace.Projects[reference.Project].Path == entered
}

// projectsWithChanges counts the projects the development changed.
func (application *Window) projectsWithChanges() int {
	count := 0
	for _, project := range application.workspace.Projects {
		if len(project.Changes) > 0 {
			count++
		}
	}
	return count
}

// Hidden tells whether a project is left out in the mode that shows only changes: read, with no
// changes. One still being read, or that could not be read, stays in sight.
func (application *Window) Hidden(project *project.Project) bool {
	// a project where only a server wrote stays, to show its files (badge and list)
	return application.onlyChanged && project.Loaded && len(project.Changes) == 0 && len(project.ServerFiles) == 0 && project.Error == nil
}

// setOnlyChanged shows only the projects with changes, or every project.
func (application *Window) setOnlyChanged(only bool) {
	application.onlyChanged = only
	application.sidebar.SetChangedFilter(only)
	application.projectsChanged()
	if only {
		application.toast = "Only the changes: projects and files"
	} else {
		application.toast = "Every project and file"
	}
}

// Folders are the folders opened, to remember them for the next time.
func (application *Window) Folders() []string { return application.workspace.Folders }

// enterCurrentProject takes the sidebar into the project of the selected row, or of the file open.
func (application *Window) enterCurrentProject() {
	if row, ok := application.sidebar.SelectedRow(); ok && row.Project >= 0 && application.focus == sidebarPane {
		application.sidebar.Enter(application, row.Project)
		return
	}
	if application.viewer.IsOpen() {
		application.sidebar.Enter(application, application.viewer.Reference.Project)
	}
}

// findInProject opens the finder on the content of the project you are in: the one entered, the
// one of the row chosen in the sidebar, or the one of the file open; with none, every project.
func (application *Window) findInProject() {
	project := application.currentProject()
	if project < 0 {
		application.finder.Show(finder.ContentScope)
		return
	}
	application.finder.ShowIn(finder.ContentScope, project, application.workspace.Projects[project].Name)
}

// currentProject is the place of the project you are in, -1 for none.
func (application *Window) currentProject() int {
	if application.sidebar.Entered != "" {
		return application.projectIndex(application.sidebar.Entered)
	}
	if row, found := application.sidebar.SelectedRow(); found && row.Project >= 0 && application.focus == sidebarPane {
		return row.Project
	}
	if application.viewer.IsOpen() {
		return application.viewer.Reference.Project
	}
	return -1
}

// The system's folder chooser: its title, the job that waits for it, and what Coddy says where
// the computer has none.
const (
	openFolderTitle = "Open a folder"
	chooseFolderJob = "choose a folder"
	noFolderChooser = "This computer offers no folder chooser: give the folders to coddy when it starts"
)

// OpenFolder asks for a folder of repositories to open, with the system's own chooser, starting
// in the folder opened last; with no chooser, it says how else to open one.
func (application *Window) OpenFolder() {
	choose := application.settings.ChooseFolder
	start := ""
	if folders := application.workspace.Folders; len(folders) > 0 {
		start = folders[len(folders)-1]
	}
	application.Run(chooseFolderJob, func(stop context.Context) func() {
		answer := make(chan string, 1)
		if choose == nil || !choose(openFolderTitle, start, func(folder string) { answer <- folder }) {
			return func() { application.toast = noFolderChooser }
		}
		select {
		case folder := <-answer:
			if folder == "" {
				return nil // closed without a folder
			}
			return func() { application.openChosenFolder(folder) }
		case <-stop.Done():
			return nil
		}
	})
}

// openChosenFolder makes a folder chosen in the system's chooser the workspace, in place of the
// one open: the folder itself when it is a repository or holds none, else the repositories in it.
func (application *Window) openChosenFolder(folder string) {
	application.keepingEdits(func() {
		application.workspace.Clear()
		application.openFolders([]string{folder})
	})
}

// markedVersionControls are the version controls of the plugins on, with their markers: git first,
// unless turned off. A plugin turned on later reads only the folders opened after it.
func (application *Window) markedVersionControls() []workspace.Marked {
	var marked []workspace.Marked
	if !plugins.GitOff(application.settings.Plugins) {
		marked = append(marked, workspace.Marked{Marker: plugins.GitMarker, Control: plugins.Git})
	}
	for _, plugin := range application.settings.Plugins {
		if control := plugin.Contributes.VersionControl; plugin.Ready() && !plugin.BuiltIn && control != nil {
			marked = append(marked, workspace.Marked{Marker: control.Marker, Control: plugin.VersionControl()})
		}
	}
	return marked
}
