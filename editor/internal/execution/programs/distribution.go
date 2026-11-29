package programs

import (
	"os"
	"strings"
	"sync"
)

// The families of Linux distributions an install command can be given for, as os-release IDs; a
// derived one (Ubuntu, Manjaro, Rocky) names its family in ID_LIKE.
const (
	Fedora = "fedora"
	Debian = "debian"
	Arch   = "arch"
)

var families = []string{Fedora, Debian, Arch}

const osRelease = "/etc/os-release"

// Distribution is the running Linux's family (Fedora, Debian or Arch), or "" for any other; read once.
var Distribution = sync.OnceValue(func() string {
	content, err := os.ReadFile(osRelease)
	if err != nil {
		return "" // not Linux, or one that does not say
	}
	return distributionOf(string(content))
})

// distributionOf is the family an os-release file names: its ID, else the first of its ID_LIKE.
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
	// Red Hat's may say only "rhel": theirs are Fedora's packages and dnf
	for _, candidate := range candidates {
		if candidate == "rhel" || candidate == "centos" {
			return Fedora
		}
	}
	return ""
}
