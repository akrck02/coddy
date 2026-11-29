package languageserver

import (
	"github.com/akrck02/coddy/editor/internal/install"
	"github.com/akrck02/go-renderer/failure"
)

// Find is where a server's command is: on the PATH, or where installers put install.
func Find(server Server) (string, error) {
	path, err := install.Find(server.Command)
	if err != nil {
		return "", failure.Wrap(ServerNotFound, server.Name, err)
	}
	return path, nil
}
