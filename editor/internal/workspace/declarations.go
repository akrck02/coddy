package workspace

import "github.com/akrck02/coddy/editor/internal/project/tree"

// Declared is what a file of a project declares under its own name, and whether it was read; a
// file being read is known with no declaration.
func (workspace *Workspace) Declared(project, file string) (declared tree.Declaration, known bool) {
	declared, known = workspace.declared[project][file]
	return declared, known
}

// KeepDeclaration keeps what a file of a project declares, until the project is read again.
func (workspace *Workspace) KeepDeclaration(project, file string, declared tree.Declaration) {
	files := workspace.declared[project]
	if files == nil {
		files = map[string]tree.Declaration{}
		workspace.declared[project] = files
	}
	files[file] = declared
}
