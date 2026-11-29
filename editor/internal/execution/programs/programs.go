// Package programs finds the programs Coddy and its plugins run, and installs a missing one with
// the command its plugin gives.
package programs

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/akrck02/go-renderer/failure"
)

// installOutputLines is how many last lines of a failed install are kept to say why
const installOutputLines = 3

const administrator = "sudo"

// Find is where a program is: on the PATH, or in an installer's folder (Go's, Homebrew's) a window
// opened from the desktop may not have on its PATH.
func Find(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err == nil {
		return path, nil
	}
	for _, folder := range installFolders() {
		if found, lookErr := exec.LookPath(filepath.Join(folder, name)); lookErr == nil {
			return found, nil
		}
	}
	return "", failure.Wrap(NotFound, name, err)
}

func installFolders() []string {
	var folders []string
	if bin := os.Getenv("GOBIN"); bin != "" {
		folders = append(folders, bin)
	}
	goPath := os.Getenv("GOPATH")
	if goPath == "" {
		home, _ := os.UserHomeDir() // without a home, go install has no folder to put programs in
		goPath = filepath.Join(home, "go")
	}
	for _, each := range filepath.SplitList(goPath) {
		folders = append(folders, filepath.Join(each, "bin"))
	}
	return append(folders, "/opt/homebrew/bin", "/usr/local/bin", "/home/linuxbrew/.linuxbrew/bin")
}

// aurHelpers install Arch's user packages (the AUR) and ask for a password themselves, as sudo does.
var aurHelpers = []string{"yay", "paru"}

// AsksForPassword tells whether an install command asks for a password: "sudo dnf install pandoc", "yay -S jdtls".
func AsksForPassword(command string) bool {
	words := strings.Fields(command)
	return len(words) > 0 && (words[0] == administrator || slices.Contains(aurHelpers, words[0]))
}

// Installer is the program an install command runs to install: its first word, or the one after
// sudo ("dnf" in "sudo dnf install pandoc").
func Installer(command string) string {
	words := strings.Fields(command)
	if len(words) > 1 && words[0] == administrator {
		return words[1]
	}
	if len(words) == 0 {
		return ""
	}
	return words[0]
}

// Choose is the first command whose installer is on this computer, else the first, to be shown.
func Choose(commands []string) string {
	for _, command := range commands {
		if _, err := Find(Installer(command)); err == nil {
			return command
		}
	}
	if len(commands) == 0 {
		return ""
	}
	return commands[0]
}

// Runnable tells whether Coddy can run an install command itself: its installer is here and it
// asks for no password, which a window has no terminal to type in.
func Runnable(command string) bool {
	if AsksForPassword(command) || Installer(command) == "" {
		return false
	}
	_, err := Find(Installer(command))
	return err == nil
}

// Install runs an install command without a shell, adding environment ("GOTOOLCHAIN=auto"). A
// failure is InstallFailed, with the end of its output.
func Install(stop context.Context, command string, environment []string) error {
	words := strings.Fields(command)
	if len(words) == 0 {
		return failure.Wrap(InstallFailed, "no install command", nil)
	}
	program, err := Find(words[0])
	if err != nil {
		return failure.Wrap(InstallFailed, command, err)
	}
	running := exec.CommandContext(stop, program, words[1:]...)
	running.Env = append(os.Environ(), environment...)
	output, err := running.CombinedOutput()
	if err != nil {
		return failure.Wrap(InstallFailed, command+": "+lastLines(string(output), installOutputLines), err)
	}
	return nil
}

// lastLines are the last non-empty lines of a text, joined on one line.
func lastLines(text string, count int) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return strings.Join(lines[max(len(lines)-count, 0):], " · ")
}
