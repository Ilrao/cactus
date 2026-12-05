package fresh

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostRepoPackages(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "pacman.conf")
	os.WriteFile(conf, []byte(`[options]
Architecture = x86_64 x86_64_v3
#Include = /etc/pacman.d/comentada

[cachyos-v3]
Include = /etc/pacman.d/cachyos-v3-mirrorlist
[cachyos-core-v3]
Include = /etc/pacman.d/cachyos-v3-mirrorlist
[cachyos]
Include = /etc/pacman.d/cachyos-mirrorlist
[core]
Include = /etc/pacman.d/mirrorlist
`), 0o644)
	keys := filepath.Join(dir, "keyrings")
	os.MkdirAll(keys, 0o755)
	for _, k := range []string{"archlinux.gpg", "cachyos.gpg"} {
		os.WriteFile(filepath.Join(keys, k), nil, 0o644)
	}

	files := RepoFiles(conf, keys)
	want := "/etc/pacman.d/cachyos-v3-mirrorlist|/etc/pacman.d/cachyos-mirrorlist|/etc/pacman.d/mirrorlist|" + keys + "/archlinux.gpg|" + keys + "/cachyos.gpg"
	if strings.Join(files, "|") != want {
		t.Fatalf("%v", files)
	}

	owners := map[string]string{
		"/etc/pacman.d/cachyos-v3-mirrorlist": "cachyos-v3-mirrorlist",
		"/etc/pacman.d/cachyos-mirrorlist":    "cachyos-mirrorlist",
		"/etc/pacman.d/mirrorlist":            "pacman-mirrorlist",
		keys + "/archlinux.gpg":               "archlinux-keyring",
		keys + "/cachyos.gpg":                 "cachyos-keyring",
	}
	orig := Owner
	defer func() { Owner = orig }()
	Owner = func(f string) string { return owners[f] }
	got := strings.Join(repoPackages(files), " ")
	if got != "archlinux-keyring cachyos-keyring cachyos-mirrorlist cachyos-v3-mirrorlist pacman-mirrorlist" {
		t.Fatal(got)
	}
}
