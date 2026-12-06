// Package distro detecta la distribución Linux en la que corre cactus.
package distro

import (
	"bufio"
	"io"
	"os"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Family agrupa distros que comparten gestor de paquetes.
type Family string

const (
	FamilyArch    Family = "arch"
	FamilyDebian  Family = "debian"
	FamilyUnknown Family = "unknown"
)

// Info es lo que cactus necesita saber de la distro.
type Info struct {
	ID        string // ID de /etc/os-release, por ejemplo "cachyos"
	Name      string // PRETTY_NAME
	IDLike    []string
	Family    Family
	Supported bool
}

// supported son las distros soportadas en esta etapa.
var supported = map[string]bool{
	"arch":    true,
	"cachyos": true,
}

// Detect lee /etc/os-release.
func Detect() (Info, error) {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return Info{}, i18n.Errorf("no se pudo leer /etc/os-release: %w", err)
	}
	defer f.Close()
	return Parse(f)
}

// Parse interpreta el contenido de un archivo os-release.
func Parse(r io.Reader) (Info, error) {
	vals := map[string]string{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		vals[k] = strings.Trim(v, `"'`)
	}
	if err := sc.Err(); err != nil {
		return Info{}, err
	}

	info := Info{
		ID:     strings.ToLower(vals["ID"]),
		Name:   vals["PRETTY_NAME"],
		IDLike: strings.Fields(strings.ToLower(vals["ID_LIKE"])),
	}
	info.Family = familyOf(info.ID, info.IDLike)
	info.Supported = supported[info.ID]
	return info, nil
}

func familyOf(id string, like []string) Family {
	for _, v := range append([]string{id}, like...) {
		switch v {
		case "arch":
			return FamilyArch
		case "debian", "ubuntu":
			return FamilyDebian
		}
	}
	return FamilyUnknown
}
