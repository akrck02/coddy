// Package gradle is what Coddy knows of Gradle: what its builds publish and depend on, a
// fingerprint of a project's build files, whether a project can be imported, and a Gradle home of
// a server's own whose daemons it stops.
package gradle

// Help is the help for servers that import Gradle builds (languageserver.Home and
// languageserver.Builds): a Gradle home of their own, and what a project's build files are.
var Help = help{}

type help struct{}

func (help) Prepare(dataFolder string) []string { return PrepareHome(dataFolder) }

func (help) StopDaemons(dataFolder string) int { return StopDaemons(dataFolder) }

func (help) Daemons(dataFolder string) int { return Daemons(dataFolder) }

func (help) Fingerprint(project string) string { return Fingerprint(project) }

func (help) CannotImport(project string) string { return CannotImport(project) }
