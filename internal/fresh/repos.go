package fresh

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// RepoFiles devuelve los archivos de los que depende la configuración de
// pacman: las listas de servidores que incluye pacman.conf (Include = …) y
// los llaveros instalados. El sistema nuevo copia pacman.conf del ISO, así
// que necesita los paquetes que traen esos archivos; si no, pacman no
// arranca (pasaba con el ISO de CachyOS: faltaba cachyos-mirrorlist).
func RepoFiles(pacmanConf, keyringDir string) []string {
	seen := map[string]bool{}
	var files []string
	add := func(f string) {
		if f != "" && !seen[f] {
			seen[f] = true
			files = append(files, f)
		}
	}
	if f, err := os.Open(pacmanConf); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
			if ok && strings.TrimSpace(k) == "Include" {
				add(strings.TrimSpace(v))
			}
		}
		f.Close()
	}
	keyrings, _ := filepath.Glob(filepath.Join(keyringDir, "*.gpg"))
	sort.Strings(keyrings)
	for _, k := range keyrings {
		add(k)
	}
	return files
}

// Owner dice qué paquete instaló un archivo (pacman -Qoq); se reemplaza en
// las pruebas.
var Owner = func(file string) string {
	out, err := exec.Command("pacman", "-Qoq", file).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// HostRepoPackages son los paquetes del ISO que traen sus repositorios y
// llaves (por ejemplo cachyos-mirrorlist, cachyos-v3-mirrorlist y
// cachyos-keyring en el de CachyOS), para instalarlos en el sistema nuevo.
func HostRepoPackages() []string {
	return repoPackages(RepoFiles("/etc/pacman.conf", "/usr/share/pacman/keyrings"))
}

func repoPackages(files []string) []string {
	seen := map[string]bool{}
	var pkgs []string
	for _, f := range files {
		if p := Owner(f); p != "" && !seen[p] {
			seen[p] = true
			pkgs = append(pkgs, p)
		}
	}
	sort.Strings(pkgs)
	return pkgs
}
