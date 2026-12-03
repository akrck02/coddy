package window

import (
	"context"
	"maps"
	"slices"

	"github.com/akrck02/coddy/editor/internal/languageserver/fleet"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/project/serverfiles"
	"github.com/akrck02/coddy/editor/internal/ui/chosenfolder"
	"github.com/akrck02/coddy/editor/internal/ui/finder"
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
	"github.com/akrck02/coddy/editor/internal/ui/viewer"
	"github.com/akrck02/coddy/editor/internal/work"
	"github.com/akrck02/coddy/editor/internal/workspace"
)

// projects opens, reads and closes the workspace's projects, and keeps what is made from them up
// to date: which are in sight, the files to find and step through, the sidebar's rows. It is the
// pane.Projects every pane and mode reads.
type projects struct {
	workspace *workspace.Workspace
	work      *work.Queue
	servers   *fleet.Fleet
	// serversWrote is what servers wrote in the repositories, kept across starts of the reader
	serversWrote *serverfiles.Record
	// marked are the version controls a folder is tried with, in order
	marked  []workspace.Marked
	sidebar *sidebar.Sidebar
	finder  *finder.Finder
	folder  *chosenfolder.Folder
	viewer  *viewer.Viewer
	edits   *edits
	toast   *pane.Toast
	// keyboard tells which pane the keyboard is in, as the project you are in follows it
	keyboard *pane.Keyboard
	// watching reads a project again when its folders change on disk
	watching watching
	// usesMode is the mode that shows uses, nil for none, told when files change under its search
	usesMode *mode.UsesHolder
	// files are the files the finder can open and the changed ones, in the sidebar's order
	files listing
	// chooseFolder is the system's folder chooser, nil for none; reopen opens a file again
	chooseFolder func(title, start string, chosen func(folder string)) bool
	reopen       func(file workspace.FileReference)
}

// open adds repositories, or the repositories inside folders, and reads them.
func (opened *projects) open(folders []string) {
	if opened.viewer.Editing.Unsaved() {
		opened.edits.keep(func() { opened.open(folders) })
		return
	}
	opened.workspace.Marked = opened.marked
	opened.workspace.AddFolders(folders)
	opened.viewer.Close()
	opened.refreshAll()
}

// closeAll forgets every project.
func (opened *projects) closeAll() {
	if opened.viewer.Editing.Unsaved() {
		opened.edits.keep(opened.closeAll)
		return
	}
	opened.workspace.Clear()
	opened.viewer.Close()
	opened.changed()
}

// refreshAll reads every project again, counted in the status bar: ⌘R, a new base, opening.
func (opened *projects) refreshAll() {
	for index := range opened.workspace.Projects {
		opened.workspace.StartReading()
		opened.read(index, opened.workspace.DoneReading) // also when a newer reading replaced it
	}
	opened.changed()
}

// refresh reads one project again, silently, keeping the old reading in sight until the new one arrives.
func (opened *projects) refresh(index int) { opened.read(index, nil) }

// read reads one project again on another goroutine; settle runs once it ends, however.
func (opened *projects) read(index int, settle func()) {
	path := opened.workspace.Projects[index].Path
	options := opened.workspace.LoadOptions(path)
	written := opened.serversWrote
	opened.began(path)
	watching := opened.watching.watcher != nil
	opened.work.RunSettling("project "+path, func(stop context.Context) func() {
		var loaded *project.Project
		var sorting error
		var folders map[string]bool
		if !opened.work.Read(stop, func() {
			loaded = project.Load(stop, path, options)
			sorting = written.SortOut(loaded, options.WorkingTree)
			if watching {
				folders = watchedFolders(loaded, untrackedFolders(stop, loaded))
			}
		}) {
			return nil
		}
		return func() {
			if sorting != nil {
				opened.toast.Say(sorting.Error())
			}
			opened.tellUses(loaded)
			opened.workspace.Loaded(loaded)
			opened.arrived(loaded, folders)
			opened.changed()
			opened.viewer.Reopen(path, opened.reopen)
		}
	}, settle)
}

// tellUses tells the uses mode when a reading found other files, or other texts of the changed or servers' ones.
func (opened *projects) tellUses(loaded *project.Project) {
	index := opened.workspace.ProjectIndex(loaded.Path)
	if index < 0 || *opened.usesMode == nil {
		return
	}
	before := opened.workspace.Projects[index]
	same := slices.Equal(before.Files, loaded.Files) && maps.Equal(before.Fingerprints, loaded.Fingerprints) &&
		slices.Equal(before.ServerFiles, loaded.ServerFiles)
	if before.Loaded && !same {
		(*opened.usesMode).FilesChanged()
	}
}

// changed rebuilds what is made from the projects: the finder's files, the order of the changed
// files and the sidebar's rows.
func (opened *projects) changed() {
	opened.servers.ProjectsChanged()
	opened.files.relist(opened.workspace.Projects, opened.Hidden)
	opened.finder.Stale = true
	opened.sidebar.Invalidate()
	opened.folder.Shown = opened.folder.Shown && opened.folder.Project < len(opened.workspace.Projects)
}

// Relist lists the files again, as what a mode lists changed.
func (opened *projects) Relist() { opened.sidebar.Invalidate() }

// Shows tells whether a file is among those n, m and v go through: every project's, or only
// those of the project the sidebar is in.
func (opened *projects) Shows(reference workspace.FileReference) bool {
	entered := opened.sidebar.Entered
	return entered == "" || opened.workspace.Projects[reference.Project].Path == entered
}

// Hidden tells whether a project is left out in the mode that shows only changes: read, with no
// changes. One still being read, or that could not be read, stays in sight.
func (opened *projects) Hidden(project *project.Project) bool {
	// a project where only a server wrote stays, to show its files (badge and list)
	return opened.sidebar.OnlyChanged() && project.Loaded && len(project.Changes) == 0 && len(project.ServerFiles) == 0 && project.Error == nil
}

// Searchable tells whether the finder's content search looks in a project: read, in sight, and
// the one entered, if any.
func (opened *projects) Searchable(index int) bool {
	project := opened.workspace.Projects[index]
	return project.Loaded && !opened.Hidden(project) && opened.Shows(workspace.FileReference{Project: index})
}

// ChangedFiles are the files the development changed, in the order n goes through them.
func (opened *projects) ChangedFiles() []workspace.FileReference { return opened.files.changed }

// setOnlyChanged shows only the projects with changes, or every project.
func (opened *projects) setOnlyChanged(only bool) {
	opened.sidebar.SetChangedFilter(only)
	opened.changed()
	if only {
		opened.toast.Say("Only the changes: projects and files")
	} else {
		opened.toast.Say("Every project and file")
	}
}

// ShowEveryProject shows the projects with no changes again.
func (opened *projects) ShowEveryProject() { opened.setOnlyChanged(false) }

// findIn opens the finder on the content of the project you are in: the one entered, the
// one of the row chosen in the sidebar, or the one of the file open; with none, every project.
func (opened *projects) findIn() {
	project := opened.current()
	if project < 0 {
		opened.finder.Show(finder.ContentScope)
		return
	}
	opened.finder.ShowIn(finder.ContentScope, project, opened.workspace.Projects[project].Name)
}

// current is the place of the project you are in, -1 for none.
func (opened *projects) current() int {
	if opened.sidebar.Entered != "" {
		return opened.workspace.ProjectIndex(opened.sidebar.Entered)
	}
	if row, found := opened.sidebar.SelectedRow(); found && row.Project >= 0 && opened.keyboard.Focus == pane.SidebarFocus {
		return row.Project
	}
	if opened.viewer.IsOpen() {
		return opened.viewer.Reference.Project
	}
	return -1
}

// toggleWorkingTree counts the changes not committed yet, or the commits only; the files are read
// again, from disk or from the last commit.
func (opened *projects) toggleWorkingTree() {
	counted := opened.workspace.ToggleWorkingTree()
	opened.refreshAll()
	opened.toast.Say(workingTreeNote(counted))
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
func (opened *projects) OpenFolder() {
	choose := opened.chooseFolder
	start := ""
	if folders := opened.workspace.Folders; len(folders) > 0 {
		start = folders[len(folders)-1]
	}
	opened.work.Run(chooseFolderJob, func(stop context.Context) func() {
		answer := make(chan string, 1)
		if choose == nil || !choose(openFolderTitle, start, func(folder string) { answer <- folder }) {
			return func() { opened.toast.Say(noFolderChooser) }
		}
		select {
		case folder := <-answer:
			if folder == "" {
				return nil // closed without a folder
			}
			return func() { opened.openChosen(folder) }
		case <-stop.Done():
			return nil
		}
	})
}

// openChosen makes a folder chosen in the system's chooser the workspace, in place of the one
// open: the folder itself when it is a repository or holds none, else the repositories in it.
func (opened *projects) openChosen(folder string) {
	opened.edits.keep(func() {
		opened.workspace.Clear()
		opened.open([]string{folder})
	})
}
