package window

import (
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/dialogs"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// baseChoice is the dialog that chooses what to compare against, for one project or for every
// one, and compares the projects again once it is answered.
type baseChoice struct {
	dialog    dialogs.Base
	workspace *workspace.Workspace
	// refresh reads a project again, by its place; refreshAll reads every one again; relist lists
	// the files again, as what is compared changed
	refresh    func(project int)
	refreshAll func()
	relist     func()
}

// open asks what to compare against for the project shown, or for every project with none.
func (choice *baseChoice) open(shown *project.Project) {
	project := ""
	if shown != nil {
		project = shown.Path
	}
	ref := choice.workspace.Base
	if base, chosen := choice.workspace.BaseOf(project); project != "" && chosen {
		ref = base
	}
	choice.dialog.OpenFor(project, ref)
}

// isOpen tells whether the dialog is open.
func (choice *baseChoice) isOpen() bool { return choice.dialog.Open }

// build shows the dialog, and compares against the base chosen.
func (choice *baseChoice) build(context *ui.Context) {
	if chosen, asked := choice.dialog.Build(context); asked {
		choice.apply(chosen)
	}
}

// apply compares every project, or the one chosen, against the base, leaving the pull request
// reviewed in each project it compares again.
func (choice *baseChoice) apply(chosen dialogs.Comparison) {
	if chosen.Project == "" {
		choice.workspace.SetBaseForAll(chosen.Ref)
		choice.refreshAll()
		return
	}
	choice.workspace.SetBase(chosen.Project, chosen.Ref)
	if index := choice.workspace.ProjectIndex(chosen.Project); index >= 0 {
		choice.refresh(index)
	}
	choice.relist()
}
