package jvm

// Gradle is the help for servers that import Gradle builds (lsp.Home and lsp.Builds): a Gradle
// home of their own, and what a project's build files are.
var Gradle = gradleHelp{}

type gradleHelp struct{}

func (gradleHelp) Prepare(dataFolder string) []string { return PrepareHome(dataFolder) }

func (gradleHelp) StopDaemons(dataFolder string) int { return StopDaemons(dataFolder) }

func (gradleHelp) Daemons(dataFolder string) int { return Daemons(dataFolder) }

func (gradleHelp) Fingerprint(project string) string { return Fingerprint(project) }

func (gradleHelp) CannotImport(project string) string { return CannotImport(project) }
