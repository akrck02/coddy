package plugins

import "slices"

const coddyAuthor = "Coddy"

// TODO(akrck02): a name and an author can be copied by anyone; verify a plugin by a signature of
// its folder once plugins are shared beyond Coddy's own repository.

// coddyPlugins are the plugins in Coddy's own repository, in plugins/.
var coddyPlugins = []string{"go", "java", "kotlin", "github", "azure-devops", "python"}

// isVerified tells whether a plugin is built in, or from Coddy's repository and saying so.
func isVerified(plugin *Plugin) bool {
	return plugin.BuiltIn || (plugin.Author == coddyAuthor && slices.Contains(coddyPlugins, plugin.Name))
}
