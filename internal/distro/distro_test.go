package distro

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		name      string
		osRelease string
		id        string
		family    Family
		supported bool
	}{
		{"cachyos", "NAME=\"CachyOS Linux\"\nPRETTY_NAME=\"CachyOS\"\nID=cachyos\nID_LIKE=arch\n", "cachyos", FamilyArch, true},
		{"arch", "NAME=\"Arch Linux\"\nID=arch\n", "arch", FamilyArch, true},
		{"endeavour", "ID=endeavouros\nID_LIKE=arch\n", "endeavouros", FamilyArch, false},
		{"debian", "ID=debian\n", "debian", FamilyDebian, false},
		{"fedora", "ID=fedora\n", "fedora", FamilyUnknown, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			info, err := Parse(strings.NewReader(c.osRelease))
			if err != nil {
				t.Fatal(err)
			}
			if info.ID != c.id || info.Family != c.family || info.Supported != c.supported {
				t.Fatalf("got %+v", info)
			}
		})
	}
}
