package programs

import "testing"

// A distribution is known by its family, also when it is built on one, so it takes the commands
// of the package manager it has.
func TestADistributionIsKnownByItsFamily(test *testing.T) {
	cases := map[string]string{
		"NAME=\"Fedora Linux\"\nID=fedora\nVERSION_ID=43\n":   Fedora,
		"ID=debian\nVERSION_ID=\"13\"\n":                      Debian,
		"ID=ubuntu\nID_LIKE=debian\n":                         Debian,
		"ID=pop\nID_LIKE=\"ubuntu debian\"\n":                 Debian,
		"ID=arch\n":                                           Arch,
		"ID=manjaro\nID_LIKE=arch\n":                          Arch,
		"ID=\"rocky\"\nID_LIKE=\"rhel centos fedora\"\n":      Fedora,
		"ID=\"almalinux\"\nID_LIKE=\"rhel\"\n":                Fedora,
		"ID=opensuse-tumbleweed\nID_LIKE=\"opensuse suse\"\n": "",
		"": "",
	}
	for content, want := range cases {
		if got := distributionOf(content); got != want {
			test.Errorf("%q is of the family %q, want %q", content, got, want)
		}
	}
}
