// Package dialogs holds the window's sheets. Each shows what it is given and tells what was
// chosen; the window does what that means.
package dialogs

import (
	"strings"

	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// everyProject is the base dialog's tab that compares every project.
const everyProject = 1

// Base asks what the projects are compared against: a ref, for one project or for every one.
type Base struct {
	Open      bool
	focusNext bool
	ref       string
	forAll    int    // 0: the project the dialog was opened for, everyProject: every one
	project   string // the path of the project it was opened for, "" for none
}

// Comparison is what the base dialog chose: a ref, and the project's path it is for, "" for every one.
type Comparison struct {
	Ref     string
	Project string
}

// OpenFor opens the dialog on a ref, for a project's path; "" offers every project alone.
func (dialog *Base) OpenFor(project, ref string) {
	*dialog = Base{Open: true, focusNext: true, ref: ref, project: project}
	if project == "" {
		dialog.forAll = everyProject
	}
}

// Build shows the dialog while it is open; it tells what was chosen in the frame it is chosen.
func (dialog *Base) Build(context *ui.Context) (chosen Comparison, asked bool) {
	if !dialog.Open {
		return Comparison{}, false
	}
	if context.Sheet("Compare against", ui.SheetOptions{}, func() { asked = dialog.buildSheet(context) }) {
		dialog.Open = false
	}
	if !asked {
		return Comparison{}, false
	}
	dialog.Open = false
	chosen = Comparison{Ref: strings.TrimSpace(dialog.ref)}
	if dialog.forAll != everyProject {
		chosen.Project = dialog.project
	}
	return chosen, true
}

// buildSheet is the dialog's content. It tells whether the base was asked for.
func (dialog *Base) buildSheet(context *ui.Context) bool {
	asked := false
	context.Caption("A branch, a tag or a commit. Empty: each project's default branch (origin/main, master…).")
	if dialog.focusNext {
		context.FocusField("base")
		dialog.focusNext = false
	}
	if context.EntryField("base", &dialog.ref, ui.TextFieldOptions{Placeholder: "origin/master", Weight: draw2d.Mono}) {
		asked = true
	}
	if dialog.project != "" {
		context.Tabs("base scope", &dialog.forAll, workspace.BaseName(dialog.project), "Every project")
	}
	context.Row(func() {
		context.Spacer()
		if context.Button("Cancel") {
			dialog.Open = false
		}
		if context.PrimaryButton("Compare") {
			asked = true
		}
	})
	return asked
}
