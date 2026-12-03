package languageserver

import "path/filepath"

// standIns are folders given to a server in place of projects, by project.
type standIns map[string]string

// folderOf is the folder a project is given to the server as: its stand-in, or itself.
func (given standIns) folderOf(project string) string {
	if standIn, found := given[project]; found {
		return standIn
	}
	return project
}

// projectOf is the project a folder the server names stands for: itself, unless it is a stand-in.
func (given standIns) projectOf(folder string) string {
	for project, standIn := range given {
		if standIn == folder {
			return project
		}
	}
	return folder
}

// AddFolder adds a workspace folder to a server that runs for the whole window.
func (client *Client) AddFolder(folder string) error { return client.changeFolder(folder, true) }

// RemoveFolder takes a workspace folder away from a server that runs for the whole window.
func (client *Client) RemoveFolder(folder string) error { return client.changeFolder(folder, false) }

// changeFolder adds or removes a workspace folder and tells the server, when it is not so already.
func (client *Client) changeFolder(folder string, add bool) error {
	if !client.report.noteFolder(folder, add) {
		return nil
	}
	changed := []map[string]string{{"uri": FileURI(client.standIns.folderOf(folder)), "name": filepath.Base(folder)}}
	event := map[string]any{"added": changed, "removed": []map[string]string{}}
	if !add {
		event = map[string]any{"added": []map[string]string{}, "removed": changed}
	}
	return client.conn.Notify("workspace/didChangeWorkspaceFolders", map[string]any{"event": event})
}

// FollowsFolders tells whether the server follows workspace folders added and removed while it
// runs; one that does not must be started again to read others.
func (client *Client) FollowsFolders() bool { return client.followsFolders }
