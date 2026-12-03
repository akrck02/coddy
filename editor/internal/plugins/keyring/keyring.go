// Package keyring keeps secrets in the system's keyring through its own program: secret-tool on
// Linux, security on macOS. A system without such a program has no keyring here.
package keyring

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/install"
	"github.com/akrck02/go-renderer/failure"
)

// answerSeconds leaves time to type a locked keyring's password, and gives up one that hangs.
const answerSeconds = 60

// macNotFoundStatus is the exit status of security for a password it does not keep.
const macNotFoundStatus = 44

const (
	reading = iota
	writing
	deleting
)

// TODO(akrck02): Windows' Credential Manager has no program that reads a secret back; it needs
// its API (CredReadW, through syscall), and until then Windows has no keyring here.

// System is the system's keyring.
var System = system{}

type system struct{}

type invocation struct {
	program   string
	arguments []string
	input     string
}

// Read is the secret kept for an account of a service: NotFound when there is none.
func (system) Read(service, account string) (string, error) {
	output, err := run(runtime.GOOS, reading, service, account, "")
	if err != nil {
		return "", err
	}
	// security always ends the secret with a line break
	return strings.TrimSuffix(output, "\n"), nil
}

// Write keeps a secret for an account of a service, replacing any kept before.
func (system) Write(service, account, secret string) error {
	_, err := run(runtime.GOOS, writing, service, account, secret)
	return err
}

// Delete forgets the secret kept for an account of a service; one never kept is not an error.
func (system) Delete(service, account string) error {
	_, err := run(runtime.GOOS, deleting, service, account, "")
	if errors.Is(err, NotFound) {
		return nil
	}
	return err
}

func run(system string, asked int, service, account, secret string) (string, error) {
	invoked, known := invocationOf(system, asked, service, account, secret)
	if !known {
		return "", NotAvailable
	}
	program, err := install.Find(invoked.program)
	if err != nil {
		return "", failure.Wrap(NotAvailable, invoked.program, err)
	}
	waiting, cancel := context.WithTimeout(context.Background(), answerSeconds*time.Second)
	defer cancel()
	command := exec.CommandContext(waiting, program, invoked.arguments...)
	command.Stdin = strings.NewReader(invoked.input)
	var output, errorOutput bytes.Buffer
	command.Stdout, command.Stderr = &output, &errorOutput
	if err := command.Run(); err != nil {
		return "", problemOf(system, errorOutput.String(), err)
	}
	return output.String(), nil
}

// problemOf is NotFound for a secret the program does not keep, else Failed with what it wrote.
func problemOf(system, errorOutput string, err error) error {
	var exited *exec.ExitError
	if errors.As(err, &exited) {
		// secret-tool ends with 1 and says nothing when it keeps no such secret
		silent := system == "linux" && strings.TrimSpace(errorOutput) == ""
		if silent || (system == "darwin" && exited.ExitCode() == macNotFoundStatus) {
			return NotFound
		}
	}
	return failure.Wrap(Failed, strings.TrimSpace(errorOutput), err)
}

// invocationOf's known is false on a system without a keyring Coddy knows.
func invocationOf(system string, asked int, service, account, secret string) (invoked invocation, known bool) {
	switch system {
	case "linux":
		return secretTool(asked, service, account, secret), true
	case "darwin":
		return security(asked, service, account, secret), true
	}
	return invocation{}, false
}

// secretTool passes the secret on standard input, as other programs can read arguments.
func secretTool(asked int, service, account, secret string) invocation {
	attributes := []string{"service", service, "account", account}
	switch asked {
	case writing:
		label := "--label=" + service + " " + account
		return invocation{program: "secret-tool", arguments: append([]string{"store", label}, attributes...), input: secret}
	case deleting:
		return invocation{program: "secret-tool", arguments: append([]string{"clear"}, attributes...)}
	}
	return invocation{program: "secret-tool", arguments: append([]string{"lookup"}, attributes...)}
}

func security(asked int, service, account, secret string) invocation {
	const program = "/usr/bin/security"
	attributes := []string{"-s", service, "-a", account}
	switch asked {
	case writing:
		// the secret is briefly readable on the command line: security takes it no other way
		// without asking interactively
		arguments := append(append([]string{"add-generic-password", "-U"}, attributes...), "-w", secret)
		return invocation{program: program, arguments: arguments}
	case deleting:
		return invocation{program: program, arguments: append([]string{"delete-generic-password"}, attributes...)}
	}
	return invocation{program: program, arguments: append(append([]string{"find-generic-password"}, attributes...), "-w")}
}
