package chosenfolder

import (
	"slices"
	"testing"
)

func TestAFolderChosenIsNamedByItsProjectThenEachFolderDownToIt(test *testing.T) {
	var folder Folder
	folder.Show(1, "lighthouse", "src/lamp")
	if !folder.Shown || folder.Project != 1 || folder.Path != "src/lamp" {
		test.Errorf("the folder shown is %+v", folder)
	}
	if crumbs := folder.Crumbs(); !slices.Equal(crumbs, []string{"lighthouse", "src", "lamp"}) {
		test.Errorf("the title's crumbs are %v", crumbs)
	}
	folder.Show(0, "harbour", "")
	if crumbs := folder.Crumbs(); !slices.Equal(crumbs, []string{"harbour"}) {
		test.Errorf("a project's top is named %v, want its project alone", crumbs)
	}
}
