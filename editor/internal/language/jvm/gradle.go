package jvm

// Gradle is the lsp.Gradle help for servers that import Gradle builds: a Gradle home of their own,
// and each project's model kept so the next start need not import it.
var Gradle = gradleHelp{}

type gradleHelp struct{}

func (gradleHelp) PrepareHome(dataFolder string) []string { return PrepareHome(dataFolder) }

func (gradleHelp) StopDaemons(dataFolder string) int { return StopDaemons(dataFolder) }

func (gradleHelp) Daemons(dataFolder string) int { return Daemons(dataFolder) }

func (gradleHelp) CannotImport(project string) string { return CannotImport(project) }

func (gradleHelp) Fingerprint(project string) string { return Fingerprint(project) }

func (gradleHelp) HasModel(dataFolder, project, fingerprint string) bool {
	return HasModel(dataFolder, project, fingerprint)
}

func (gradleHelp) ModelFolder(dataFolder, project string) string {
	return ModelFolder(dataFolder, project)
}

func (gradleHelp) ExportFolder(dataFolder string) string { return ExportFolder(dataFolder) }

func (gradleHelp) ModelOf(whole map[string]any, project string) (map[string]any, int) {
	return ModelOf(whole, project)
}

func (gradleHelp) Modules(whole map[string]any) int { return Modules(whole) }

func (gradleHelp) KeepModel(dataFolder, project, fingerprint string, model map[string]any) error {
	return KeepModel(dataFolder, project, fingerprint, model)
}
