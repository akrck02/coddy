package languageserver

import (
	"os"
	"os/exec"
	"strings"

	"github.com/akrck02/coddy/editor/internal/install"
	"github.com/akrck02/go-renderer/failure"
)

// commandOf is the command that runs a server, with its data folder, memory and Gradle home.
func commandOf(path string, server Server, dataFolder string) *exec.Cmd {
	arguments := append([]string(nil), server.Arguments...)
	if server.DataFlag != "" && dataFolder != "" {
		arguments = append(arguments, server.DataFlag, dataFolder)
	}
	environment := append(os.Environ(), server.Environment...)
	if server.ownsHome(dataFolder) {
		environment = append(environment, server.Import.Help.Home.Prepare(dataFolder)...)
	}
	switch {
	case server.Memory.Most != "" && server.Memory.Flag != "":
		arguments = append(arguments, server.Memory.Flag+server.Memory.Most)
	case server.Memory.Most != "" && server.Memory.Variable != "":
		options := append([]string{"-Xmx" + server.Memory.Most}, server.Memory.JVMOptions...)
		environment = append(environment, server.Memory.Variable+"="+strings.Join(options, " "))
	}
	command := exec.Command(path, arguments...)
	command.Env = environment
	return command
}

// firstOf is the root, or the first folder when there is no root.
func firstOf(root string, folders []string) string {
	if root == "" && len(folders) > 0 {
		return folders[0]
	}
	return root
}

// Find is where a server's command is: on the PATH, or where installers put install.
func Find(server Server) (string, error) {
	path, err := install.Find(server.Command)
	if err != nil {
		return "", failure.Wrap(ServerNotFound, server.Name, err)
	}
	return path, nil
}
