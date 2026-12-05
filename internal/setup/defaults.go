package setup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// filesDesktop es el .desktop de cada gestor de archivos (Yazi corre en la
// terminal: no se pone como predeterminado para abrir carpetas).
var filesDesktop = map[string]string{
	"nautilus": "org.gnome.Nautilus.desktop",
	"thunar":   "thunar.desktop",
	"ski":      "ski.desktop",
}

const portalsHeader = "# Generado por cactus: Ski elige los archivos en los diálogos de Abrir y Guardar.\n"

// portalsConf es el niri-portals.conf de Niri con Ski para elegir
// archivos (y GNOME si Ski no está).
const portalsConf = portalsHeader + `[preferred]
default=gnome;gtk;
org.freedesktop.impl.portal.Access=gtk;
org.freedesktop.impl.portal.Notification=gtk;
org.freedesktop.impl.portal.Secret=oo7-portal;gnome-keyring;
org.freedesktop.impl.portal.FileChooser=ski;gnome;gtk;
`

// defaultAppsStep pone el gestor de archivos elegido como predeterminado
// para abrir carpetas y, si es Ski, también para los diálogos de archivos.
func defaultAppsStep(_ context.Context, e Env) ([]string, error) {
	files := first(e.chosen("files"))
	var out []string

	if id, ok := filesDesktop[files]; ok {
		path := filepath.Join(e.ConfigDir, "mimeapps.list")
		changed, err := setMimeDefault(path, "inode/directory", id)
		if err != nil {
			return nil, err
		}
		out = append(out, done(changed, "Carpetas: se abren con "+files, "Las carpetas ya se abrían con "+files)...)
	}

	portals := filepath.Join(e.ConfigDir, "xdg-desktop-portal", "niri-portals.conf")
	if files == "ski" {
		changed, err := writeFile(portals, portalsConf)
		if err != nil {
			return out, err
		}
		if changed {
			out = append(out, "Diálogos de Abrir y Guardar con Ski (se aplica en la próxima sesión)")
		}
	} else if b, err := os.ReadFile(portals); err == nil && strings.HasPrefix(string(b), portalsHeader) {
		// Era de cactus para Ski y ya no se eligió: vuelven los de Niri.
		if err := os.Remove(portals); err != nil {
			return out, err
		}
		out = append(out, "Diálogos de archivos: vuelven los de siempre")
	}
	return out, nil
}

// setMimeDefault deja mime=desktop en [Default Applications] de
// mimeapps.list, sin tocar el resto del archivo.
func setMimeDefault(path, mime, desktop string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	entry := mime + "=" + desktop
	section, inDefaults, set := -1, false, false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			inDefaults = t == "[Default Applications]"
			if inDefaults {
				section = i
			}
			continue
		}
		if inDefaults && strings.HasPrefix(t, mime+"=") {
			if t == entry {
				return false, nil
			}
			lines[i], set = entry, true
		}
	}
	switch {
	case set:
	case section >= 0:
		lines = append(lines[:section+1], append([]string{entry}, lines[section+1:]...)...)
	default:
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, "[Default Applications]", entry)
	}
	return writeFile(path, strings.Join(lines, "\n")+"\n")
}
