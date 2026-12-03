package manifest

import "testing"

// A plugin written for the declared format gets only what it declares; one written before keeps
// what the first format implied.
func TestOnlyTheFirstFormatImpliesTheNotificationsItsServersSend(test *testing.T) {
	declaring := func(format int) Manifest {
		return Manifest{Format: format, Name: "lamp", Command: []string{"lamp-server"}, Speaks: SpeaksLanguageServer,
			Contributes: Contributions{LanguageServer: &LanguageServer{Languages: []string{"go"}}}}
	}
	first, _ := declaring(0).Server()
	if first.StatusMethod != firstFormatStatusMethod || first.Import.Log != firstFormatImportLog {
		test.Errorf("a plugin.json of no format follows %q and %+v", first.StatusMethod, first.Import.Log)
	}
	declared, _ := declaring(DeclaredFormat).Server()
	if declared.StatusMethod != "" || declared.Import.Log.Method != "" {
		test.Errorf("a plugin.json of format 2 follows %q and %+v, though it declares neither", declared.StatusMethod, declared.Import.Log)
	}
}
