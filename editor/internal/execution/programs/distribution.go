package programs

import (
	"os"
	"strings"
	"sync"
)

// The families of Linux distributions an install command can be given for, named as their
// os-release ID: a distribution built on one (Ubuntu on Debian, Manjaro on Arch, Rocky on Fedora)
// says so in its ID_LIKE, and takes its family's commands.
const (
	Fedora = "fedora"
	Debian = "debian"
	Arch   = "arch"
)

// families are the families known, in the order an ID_LIKE is not needed to choose between them.
var families = []string{Fedora, Debian, Arch}

// osRelease is the file that names the Linux distribution running.
const osRelease = "/etc/os-release"

// Distribution is the family of the Linux distribution running: Fedora, Debian or Arch, or "" on
// another system or a distribution of none of them. It is read once.
var Distribution = sync.OnceValue(func() string {
	content, err := os.ReadFile(osRelease)
	if err != nil {
		return "" // not Linux, or a Linux that does not say: only the system's commands apply
	}
	return distributionOf(string(content))
})

// distributionOf is the family an os-release file names: its ID when it is one, else the first
// of its ID_LIKE that is.
func distributionOf(content string) string {
	fields := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if found {
			fields[key] = strings.Trim(value, `"'`)
		}
	}
	candidates := append([]string{fields["ID"]}, strings.Fields(fields["ID_LIKE"])...)
	for _, candidate := range candidates {
		for _, family := range families {
			if candidate == family {
				return family
			}
		}
	}
	// Red Hat's say "rhel centos fedora" or only "rhel": theirs are Fedora's packages and dnf
	for _, candidate := range candidates {
		if candidate == "rhel" || candidate == "centos" {
			return Fedora
		}
	}
	return ""
}
