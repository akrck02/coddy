package fleet

import (
	"context"
	"time"

	"github.com/akrck02/coddy/editor/internal/install"
)

// installWait is how long a server's install may take: go install builds it from its source.
const installWait = 10 * time.Minute

// Install runs a missing server's install command in the background; the next file starts it.
func (fleet *Fleet) Install(name string) {
	server, found := fleet.Named(name)
	standing := fleet.standingOf(name)
	if !found || !standing.missing || standing.installing {
		return
	}
	standing.installing = true
	fleet.touched()
	fleet.work.Run("install "+name, func(context.Context) func() {
		requestContext, cancel := context.WithTimeout(context.Background(), installWait)
		defer cancel()
		err := install.Run(requestContext, server.Install, server.InstallEnvironment)
		return func() { fleet.installed(name, err) }
	})
}

// InstallCommand is the command that installs a server of the table, "" for one it does not know.
func (fleet *Fleet) InstallCommand(name string) string {
	server, _ := fleet.Named(name)
	return server.Install
}

// installed keeps how a server's install ended: missing no more, or why it did not work.
func (fleet *Fleet) installed(name string, err error) {
	fleet.touched()
	standing := fleet.standingOf(name)
	standing.installing = false
	if err != nil {
		standing.installFailed = err.Error()
		fleet.models.Toast(name + " could not be installed")
		return
	}
	standing.missing, standing.installFailed = false, ""
	fleet.models.Toast(name + " installed: it starts with a file of its language")
}
